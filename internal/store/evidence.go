package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/ailab/researchos/internal/db"
	"github.com/ailab/researchos/internal/router"
	"github.com/jackc/pgx/v5"
)

type Evidence struct {
	ID               string          `json:"id"`
	ClaimID          string          `json:"claim_id"`
	ContractID       string          `json:"contract_id"`
	BranchID         string          `json:"branch_id"`
	RunIDs           []string        `json:"run_ids"`
	Verdict          string          `json:"verdict"`
	Scope            json.RawMessage `json:"scope"`
	Summary          json.RawMessage `json:"summary"`
	EvaluatorVersion string          `json:"evaluator_version"`
	ArtifactID       *string         `json:"artifact_id,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
}

type Verification struct {
	ID        string          `json:"id"`
	Method    string          `json:"method"`
	Status    string          `json:"status"`
	Details   json.RawMessage `json:"details"`
	CreatedAt time.Time       `json:"created_at"`
}

func (s *Store) CreateEvidence(ctx context.Context, tenantID, claimID, contractID, branchID string, runIDs []string, verdict string, scope, summary any, evaluatorVersion, artifactID string) (Evidence, error) {
	scopeRaw, err := json.Marshal(scope)
	if err != nil {
		return Evidence{}, err
	}
	sumRaw, err := json.Marshal(summary)
	if err != nil {
		return Evidence{}, err
	}
	var e Evidence
	err = s.WithTx(ctx, func(tx pgx.Tx) error {
		if err := scopeTenant(ctx, tx, "claim", claimID, tenantID); err != nil {
			return err
		}
		if err := scopeTenant(ctx, tx, "experiment_contract", contractID, tenantID); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `insert into evidence(tenant_id,claim_id,contract_id,branch_id,run_ids,verdict,scope,summary,evaluator_version,artifact_id)
			values($1,$2,$3,$4,$5,$6,$7,$8,$9,nullif($10,'')::uuid)
			returning id,claim_id,contract_id,branch_id,run_ids,verdict,scope,summary,evaluator_version,artifact_id,created_at`,
			tenantID, claimID, contractID, branchID, runIDs, verdict, scopeRaw, sumRaw, evaluatorVersion, artifactID).
			Scan(&e.ID, &e.ClaimID, &e.ContractID, &e.BranchID, &e.RunIDs, &e.Verdict, &e.Scope, &e.Summary,
				&e.EvaluatorVersion, &e.ArtifactID, &e.CreatedAt)
		if err != nil {
			return err
		}
		rel := "CONTRADICTS"
		if verdict == "supported" || verdict == "scaled" {
			rel = "SUPPORTS"
		}
		if _, err := tx.Exec(ctx, `insert into research_graph_edge(tenant_id,src_type,src_id,rel,dst_type,dst_id,status,provenance)
			values($1,'evidence',$2,$3,'claim',$4,'reviewed',$5)`,
			tenantID, e.ID, rel, claimID, sumRaw); err != nil {
			return err
		}
		for _, runID := range runIDs {
			if _, err := tx.Exec(ctx, `insert into research_graph_edge(tenant_id,src_type,src_id,rel,dst_type,dst_id,provenance)
				values($1,'evidence',$2,'DERIVED_FROM','run',$3,$4)`, tenantID, e.ID, runID, sumRaw); err != nil {
				return err
			}
		}
		return AppendEvent(ctx, tx, tenantID, "evidence", e.ID, "EvidenceCommitted", "", "",
			map[string]any{"claim_id": claimID, "verdict": verdict, "runs": runIDs})
	})
	return e, err
}

// AddVerification stores an independent check result.
func (s *Store) AddVerification(ctx context.Context, tenantID, evidenceID, method, status string, details any) error {
	raw, err := json.Marshal(details)
	if err != nil {
		return err
	}
	_, err = s.Pool.Exec(ctx, `insert into verification(tenant_id,evidence_id,method,status,details)
		values($1,$2,$3,$4,$5)`, tenantID, evidenceID, method, status, raw)
	return err
}

func (s *Store) GetEvidence(ctx context.Context, tenantID, id string) (Evidence, []Verification, error) {
	var e Evidence
	err := s.Pool.QueryRow(ctx, `select id,claim_id,contract_id,branch_id,run_ids,verdict,scope,summary,evaluator_version,artifact_id,created_at
		from evidence where tenant_id=$1 and id=$2`, tenantID, id).
		Scan(&e.ID, &e.ClaimID, &e.ContractID, &e.BranchID, &e.RunIDs, &e.Verdict, &e.Scope, &e.Summary,
			&e.EvaluatorVersion, &e.ArtifactID, &e.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return e, nil, db.ErrNotFound
	}
	if err != nil {
		return e, nil, err
	}
	rows, err := s.Pool.Query(ctx, `select id,method,status,details,created_at from verification where evidence_id=$1 order by created_at`, id)
	if err != nil {
		return e, nil, err
	}
	defer rows.Close()
	vs := []Verification{}
	for rows.Next() {
		var v Verification
		if err := rows.Scan(&v.ID, &v.Method, &v.Status, &v.Details, &v.CreatedAt); err != nil {
			return e, nil, err
		}
		vs = append(vs, v)
	}
	return e, vs, rows.Err()
}

func (s *Store) ListEvidence(ctx context.Context, tenantID, claimID string, limit int) ([]Evidence, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	q := `select id,claim_id,contract_id,branch_id,run_ids,verdict,scope,summary,evaluator_version,artifact_id,created_at
		from evidence where tenant_id=$1`
	args := []any{tenantID}
	if claimID != "" {
		q += ` and claim_id=$2`
		args = append(args, claimID)
	}
	q += fmt.Sprintf(` order by created_at desc limit $%d`, len(args)+1)
	args = append(args, limit)
	rows, err := s.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Evidence{}
	for rows.Next() {
		var e Evidence
		if err := rows.Scan(&e.ID, &e.ClaimID, &e.ContractID, &e.BranchID, &e.RunIDs, &e.Verdict, &e.Scope,
			&e.Summary, &e.EvaluatorVersion, &e.ArtifactID, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// ObservationRow is a read model joining metrics to their run.
type ObservationRow struct {
	RunID      string          `json:"run_id"`
	MetricKey  string          `json:"metric_key"`
	Value      float64         `json:"value"`
	Unit       string          `json:"unit"`
	Trial      *int            `json:"trial,omitempty"`
	Provenance json.RawMessage `json:"provenance"`
	CreatedAt  time.Time       `json:"created_at"`
}

func (s *Store) ListObservations(ctx context.Context, tenantID string, runIDs []string) ([]ObservationRow, error) {
	rows, err := s.Pool.Query(ctx, `select run_id,metric_key,value,unit,trial,provenance,created_at
		from metric_observation where tenant_id=$1 and run_id = any($2) order by created_at`, tenantID, runIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ObservationRow{}
	for rows.Next() {
		var o ObservationRow
		if err := rows.Scan(&o.RunID, &o.MetricKey, &o.Value, &o.Unit, &o.Trial, &o.Provenance, &o.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

type Failure struct {
	ID           string          `json:"id"`
	ProjectID    *string         `json:"project_id,omitempty"`
	RunID        *string         `json:"run_id,omitempty"`
	Signature    string          `json:"signature"`
	Category     string          `json:"category"`
	Cause        string          `json:"cause"`
	CauseStatus  string          `json:"cause_status"`
	Conditions   json.RawMessage `json:"conditions"`
	AttemptedFix string          `json:"attempted_fix"`
	Outcome      string          `json:"outcome"`
	Workaround   string          `json:"workaround"`
	Confidence   *float64        `json:"confidence,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
}

func (s *Store) CreateFailure(ctx context.Context, tenantID, projectID, runID, signature, category, cause, causeStatus, attemptedFix, outcome, workaround string, conditions any, confidence *float64) (Failure, error) {
	raw, err := json.Marshal(conditions)
	if err != nil {
		return Failure{}, err
	}
	var f Failure
	err = s.Pool.QueryRow(ctx, `insert into failure_record(tenant_id,project_id,run_id,signature,category,cause,cause_status,
		conditions,attempted_fix,outcome,workaround,confidence)
		values($1,nullif($2,'')::uuid,nullif($3,'')::uuid,$4,$5,$6,$7,$8,$9,$10,$11,$12)
		returning id,project_id,run_id,signature,category,cause,cause_status,conditions,attempted_fix,outcome,workaround,confidence,created_at`,
		tenantID, projectID, runID, signature, category, cause, causeStatus, raw, attemptedFix, outcome, workaround, confidence).
		Scan(&f.ID, &f.ProjectID, &f.RunID, &f.Signature, &f.Category, &f.Cause, &f.CauseStatus, &f.Conditions,
			&f.AttemptedFix, &f.Outcome, &f.Workaround, &f.Confidence, &f.CreatedAt)
	return f, err
}

func (s *Store) ListFailures(ctx context.Context, tenantID, projectID string, limit int) ([]Failure, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	q := `select id,project_id,run_id,signature,category,cause,cause_status,conditions,attempted_fix,outcome,workaround,confidence,created_at
		from failure_record where tenant_id=$1`
	args := []any{tenantID}
	if projectID != "" {
		q += ` and project_id=$2`
		args = append(args, projectID)
	}
	q += fmt.Sprintf(` order by created_at desc limit $%d`, len(args)+1)
	args = append(args, limit)
	rows, err := s.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Failure{}
	for rows.Next() {
		var f Failure
		if err := rows.Scan(&f.ID, &f.ProjectID, &f.RunID, &f.Signature, &f.Category, &f.Cause, &f.CauseStatus,
			&f.Conditions, &f.AttemptedFix, &f.Outcome, &f.Workaround, &f.Confidence, &f.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

type Report struct {
	ID          string    `json:"id"`
	ProjectID   string    `json:"project_id"`
	Status      string    `json:"status"`
	Title       string    `json:"title"`
	BodyMD      string    `json:"body_md"`
	EvidenceIDs []string  `json:"evidence_ids"`
	Limitations string    `json:"limitations"`
	CreatedAt   time.Time `json:"created_at"`
}

func (s *Store) CreateReport(ctx context.Context, tenantID, projectID, title, body, limitations string, evidenceIDs []string) (Report, error) {
	var r Report
	err := s.WithTx(ctx, func(tx pgx.Tx) error {
		if err := scopeTenant(ctx, tx, "project", projectID, tenantID); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `insert into report(tenant_id,project_id,title,body_md,limitations,evidence_ids)
			values($1,$2,$3,$4,$5,$6) returning id,project_id,status,title,body_md,evidence_ids,limitations,created_at`,
			tenantID, projectID, title, body, limitations, evidenceIDs).
			Scan(&r.ID, &r.ProjectID, &r.Status, &r.Title, &r.BodyMD, &r.EvidenceIDs, &r.Limitations, &r.CreatedAt)
		if err != nil {
			return err
		}
		for _, ev := range evidenceIDs {
			if _, err := tx.Exec(ctx, `insert into research_graph_edge(tenant_id,src_type,src_id,rel,dst_type,dst_id)
				values($1,'report',$2,'DERIVED_FROM','evidence',$3)`, tenantID, r.ID, ev); err != nil {
				return err
			}
		}
		return AppendEvent(ctx, tx, tenantID, "report", r.ID, "ReportDrafted", "", "",
			map[string]any{"project_id": projectID, "evidence": evidenceIDs})
	})
	return r, err
}

func (s *Store) GetReport(ctx context.Context, tenantID, id string) (Report, error) {
	var r Report
	err := s.Pool.QueryRow(ctx, `select id,project_id,status,title,body_md,evidence_ids,limitations,created_at
		from report where tenant_id=$1 and id=$2`, tenantID, id).
		Scan(&r.ID, &r.ProjectID, &r.Status, &r.Title, &r.BodyMD, &r.EvidenceIDs, &r.Limitations, &r.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, db.ErrNotFound
	}
	return r, err
}

func (s *Store) ListReports(ctx context.Context, tenantID, projectID string, limit int) ([]Report, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	q := `select id,project_id,status,title,body_md,evidence_ids,limitations,created_at from report where tenant_id=$1`
	args := []any{tenantID}
	if projectID != "" {
		q += ` and project_id=$2`
		args = append(args, projectID)
	}
	q += fmt.Sprintf(` order by created_at desc limit $%d`, len(args)+1)
	args = append(args, limit)
	rows, err := s.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Report{}
	for rows.Next() {
		var r Report
		if err := rows.Scan(&r.ID, &r.ProjectID, &r.Status, &r.Title, &r.BodyMD, &r.EvidenceIDs, &r.Limitations, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// RouterProfileRow mirrors model_profile for routing decisions.
type RouterProfileRow struct {
	Provider    string `json:"provider"`
	ModelID     string `json:"model_id"`
	TaskBucket  string `json:"task_bucket"`
	Alpha       int    `json:"alpha"`
	Beta        int    `json:"beta"`
	Invocations int    `json:"invocations"`
	CostMicros  int64  `json:"cost_micros"`
	LatencyMS   int64  `json:"latency_ms"`
	Version     int    `json:"version"`
}

func (s *Store) ListProfiles(ctx context.Context, tenantID string) ([]RouterProfileRow, error) {
	rows, err := s.Pool.Query(ctx, `select provider,model_id,task_bucket,alpha,beta,invocations,cost_micros,latency_ms,profile_version
		from model_profile where tenant_id=$1 order by provider,model_id,task_bucket`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RouterProfileRow{}
	for rows.Next() {
		var p RouterProfileRow
		if err := rows.Scan(&p.Provider, &p.ModelID, &p.TaskBucket, &p.Alpha, &p.Beta, &p.Invocations, &p.CostMicros, &p.LatencyMS, &p.Version); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// RecordInvocation stores a paid/unpaid model call and updates the empirical
// profile only after an independent outcome label is supplied.
func (s *Store) RecordInvocation(ctx context.Context, tenantID, taskID, provider, modelID, bucket, status string, inTok, outTok int, costMicros int64, latencyMS int, reqHash, respHash, errText string, outcomeKnown bool, success bool) error {
	return s.WithTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `insert into model_invocation(tenant_id,task_id,provider,model_id,task_bucket,status,
			input_tokens,output_tokens,cost_micros,latency_ms,request_hash,response_hash,error)
			values($1,nullif($2,'')::uuid,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
			tenantID, taskID, provider, modelID, bucket, status, inTok, outTok, costMicros, latencyMS, reqHash, respHash, errText); err != nil {
			return err
		}
		if !outcomeKnown {
			return nil
		}
		prof := router.Profile{Alpha: 1, Beta: 1}
		var invocations int
		var cost int64
		var latency int64
		var version int
		err := tx.QueryRow(ctx, `select alpha,beta,invocations,cost_micros,latency_ms,profile_version from model_profile
			where tenant_id=$1 and provider=$2 and model_id=$3 and task_bucket=$4 for update`,
			tenantID, provider, modelID, bucket).Scan(&prof.Alpha, &prof.Beta, &invocations, &cost, &latency, &version)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		prof.Invocations = invocations
		prof.CostMicros = cost
		prof.LatencyMS = latency
		prof = router.Observe(prof, success, costMicros, int64(latencyMS))
		_, err = tx.Exec(ctx, `insert into model_profile(tenant_id,provider,model_id,task_bucket,alpha,beta,invocations,
			verified_success,cost_micros,latency_ms,profile_version)
			values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
			on conflict (tenant_id,provider,model_id,task_bucket) do update set
			  alpha=excluded.alpha, beta=excluded.beta, invocations=excluded.invocations,
			  verified_success=excluded.verified_success, cost_micros=excluded.cost_micros,
			  latency_ms=excluded.latency_ms, profile_version=excluded.profile_version, updated_at=now()`,
			tenantID, provider, modelID, bucket, prof.Alpha, prof.Beta, prof.Invocations, prof.Alpha-1,
			prof.CostMicros, prof.LatencyMS, version+1)
		return err
	})
}

type GraphEdge struct {
	ID         string          `json:"id"`
	SrcType    string          `json:"src_type"`
	SrcID      string          `json:"src_id"`
	Rel        string          `json:"rel"`
	DstType    string          `json:"dst_type"`
	DstID      string          `json:"dst_id"`
	Status     string          `json:"status"`
	Confidence *float64        `json:"confidence,omitempty"`
	Provenance json.RawMessage `json:"provenance"`
	CreatedAt  time.Time       `json:"created_at"`
}

func (s *Store) ListGraph(ctx context.Context, tenantID, srcType, srcID string, limit int) ([]GraphEdge, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	q := `select id,src_type,src_id,rel,dst_type,dst_id,status,confidence,provenance,created_at
		from research_graph_edge where tenant_id=$1`
	args := []any{tenantID}
	if srcType != "" {
		q += ` and src_type=$2 and src_id=$3`
		args = append(args, srcType, srcID)
	}
	q += fmt.Sprintf(` order by created_at desc limit $%d`, len(args)+1)
	args = append(args, limit)
	rows, err := s.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []GraphEdge{}
	for rows.Next() {
		var e GraphEdge
		if err := rows.Scan(&e.ID, &e.SrcType, &e.SrcID, &e.Rel, &e.DstType, &e.DstID, &e.Status, &e.Confidence, &e.Provenance, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// MemoLookup returns the cached artifact/run for an exact key, if any.
func (s *Store) MemoLookup(ctx context.Context, tenantID, key string) (*string, *string, error) {
	var runID, artifactID *string
	err := s.Pool.QueryRow(ctx, `select run_id,artifact_id from memo_entry where cache_key=$1 and tenant_id=$2`, key, tenantID).
		Scan(&runID, &artifactID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, db.ErrNotFound
	}
	return runID, artifactID, err
}

func (s *Store) SaveMemo(ctx context.Context, tenantID, key, codeHash, datasetHash, envHash, hwHash, paramsHash, metricVersion, protocolVersion, determinism, runID, artifactID string) error {
	_, err := s.Pool.Exec(ctx, `insert into memo_entry(cache_key,tenant_id,code_hash,dataset_hash,env_hash,hardware_hash,
		params_hash,metric_version,protocol_version,determinism,run_id,artifact_id)
		values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,nullif($11,'')::uuid,nullif($12,'')::uuid)
		on conflict (cache_key) do nothing`,
		key, tenantID, codeHash, datasetHash, envHash, hwHash, paramsHash, metricVersion, protocolVersion, determinism, runID, artifactID)
	return err
}
