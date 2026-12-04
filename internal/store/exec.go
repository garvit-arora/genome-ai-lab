package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/ailab/researchos/internal/db"
	"github.com/ailab/researchos/internal/graph"
	"github.com/jackc/pgx/v5"
)

var ErrNoReadyTask = errors.New("no ready task")
var ErrLeaseInvalid = errors.New("lease invalid, expired or fenced")

type Branch struct {
	ID         string          `json:"id"`
	ProjectID  string          `json:"project_id"`
	ContractID string          `json:"contract_id"`
	Name       string          `json:"name"`
	State      string          `json:"state"`
	ParentID   *string         `json:"parent_branch_id,omitempty"`
	Checkpoint json.RawMessage `json:"checkpoint"`
	CreatedAt  time.Time       `json:"created_at"`
}

func (s *Store) CreateBranch(ctx context.Context, tenantID, projectID, contractID, name string, parentID *string, actorID string) (Branch, error) {
	var b Branch
	err := s.WithTx(ctx, func(tx pgx.Tx) error {
		if err := scopeTenant(ctx, tx, "project", projectID, tenantID); err != nil {
			return err
		}
		if err := scopeTenant(ctx, tx, "experiment_contract", contractID, tenantID); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `insert into experiment_branch(tenant_id,project_id,contract_id,name,parent_branch_id)
			values($1,$2,$3,$4,$5) returning id,project_id,contract_id,name,state,parent_branch_id,checkpoint,created_at`,
			tenantID, projectID, contractID, name, parentID).
			Scan(&b.ID, &b.ProjectID, &b.ContractID, &b.Name, &b.State, &b.ParentID, &b.Checkpoint, &b.CreatedAt)
		if err != nil {
			return err
		}
		return AppendEvent(ctx, tx, tenantID, "branch", b.ID, "BranchCreated", actorID, "",
			map[string]any{"contract_id": contractID, "name": name})
	})
	return b, err
}

func (s *Store) GetBranch(ctx context.Context, tenantID, id string) (Branch, error) {
	var b Branch
	err := s.Pool.QueryRow(ctx, `select id,project_id,contract_id,name,state,parent_branch_id,checkpoint,created_at
		from experiment_branch where tenant_id=$1 and id=$2`, tenantID, id).
		Scan(&b.ID, &b.ProjectID, &b.ContractID, &b.Name, &b.State, &b.ParentID, &b.Checkpoint, &b.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return b, db.ErrNotFound
	}
	return b, err
}

type TaskSpec struct {
	Key         string
	Kind        string
	ContractID  *string
	Input       any
	Estimated   any
	RetryPolicy any
	Priority    int
	Deps        []string
}

type Plan struct {
	ID        string    `json:"id"`
	BranchID  string    `json:"branch_id"`
	Version   int       `json:"version"`
	Status    string    `json:"status"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}

type Task struct {
	ID          string          `json:"id"`
	PlanID      string          `json:"plan_id"`
	Key         string          `json:"task_key"`
	Kind        string          `json:"kind"`
	Status      string          `json:"status"`
	ContractID  *string         `json:"contract_id,omitempty"`
	Input       json.RawMessage `json:"input"`
	Output      json.RawMessage `json:"output"`
	Estimated   json.RawMessage `json:"estimated"`
	RetryPolicy json.RawMessage `json:"retry_policy"`
	Attempts    int             `json:"attempts"`
	MaxAttempts int             `json:"max_attempts"`
	Priority    int             `json:"priority"`
	Fence       int64           `json:"fence"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type PlanDetail struct {
	Plan
	Tasks []Task              `json:"tasks"`
	Deps  map[string][]string `json:"dependencies"`
}

const taskCols = `id,plan_id,task_key,kind,status,contract_id,input,output,estimated,retry_policy,
attempts,priority,fence,created_at,updated_at`

func scanTask(row pgx.Row) (Task, error) {
	var t Task
	err := row.Scan(&t.ID, &t.PlanID, &t.Key, &t.Kind, &t.Status, &t.ContractID, &t.Input, &t.Output,
		&t.Estimated, &t.RetryPolicy, &t.Attempts, &t.Priority, &t.Fence, &t.CreatedAt, &t.UpdatedAt)
	t.MaxAttempts = maxAttempts(t.RetryPolicy)
	return t, err
}

func maxAttempts(raw json.RawMessage) int {
	var rp struct {
		MaxAttempts int `json:"max_attempts"`
	}
	if err := json.Unmarshal(raw, &rp); err != nil || rp.MaxAttempts < 1 {
		return 1
	}
	return rp.MaxAttempts
}

// CreatePlan validates the DAG (cycle/unknown dependency) and persists tasks in
// topological order. The plan starts as draft and must be approved explicitly.
func (s *Store) CreatePlan(ctx context.Context, tenantID, branchID, actorID, note string, specs []TaskSpec) (Plan, error) {
	var p Plan
	if len(specs) == 0 {
		return p, fmt.Errorf("plan must contain at least one task")
	}
	nodes := make([]graph.Node, len(specs))
	byKey := make(map[string]TaskSpec, len(specs))
	for i, sp := range specs {
		nodes[i] = graph.Node{ID: sp.Key, Deps: sp.Deps}
		if _, dup := byKey[sp.Key]; dup {
			return p, fmt.Errorf("duplicate task key %s", sp.Key)
		}
		byKey[sp.Key] = sp
	}
	g, err := graph.New(nodes)
	if err != nil {
		return p, err
	}
	order, err := g.Order()
	if err != nil {
		return p, err
	}
	err = s.WithTx(ctx, func(tx pgx.Tx) error {
		if err := scopeTenant(ctx, tx, "experiment_branch", branchID, tenantID); err != nil {
			return err
		}
		var version int
		if err := tx.QueryRow(ctx, `select coalesce(max(version),0)+1 from plan where branch_id=$1`, branchID).Scan(&version); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `insert into plan(tenant_id,branch_id,version,note,created_by)
			values($1,$2,$3,$4,nullif($5,'')::uuid) returning id,branch_id,version,status,note,created_at`,
			tenantID, branchID, version, note, actorID).Scan(&p.ID, &p.BranchID, &p.Version, &p.Status, &p.Note, &p.CreatedAt); err != nil {
			return err
		}
		ids := map[string]string{}
		for _, key := range order {
			sp := byKey[key]
			input, err := json.Marshal(sp.Input)
			if err != nil {
				return err
			}
			est, err := json.Marshal(sp.Estimated)
			if err != nil {
				return err
			}
			rp := sp.RetryPolicy
			if rp == nil {
				rp = map[string]any{"max_attempts": 2}
			}
			rpRaw, err := json.Marshal(rp)
			if err != nil {
				return err
			}
			idem := fmt.Sprintf("task:%s:%s", p.ID, key)
			var id string
			if err := tx.QueryRow(ctx, `insert into task(tenant_id,plan_id,task_key,kind,contract_id,input,estimated,retry_policy,priority,idempotency_key)
				values($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) returning id`,
				tenantID, p.ID, key, sp.Kind, sp.ContractID, input, est, rpRaw, sp.Priority, idem).Scan(&id); err != nil {
				return err
			}
			ids[key] = id
		}
		for _, key := range order {
			for _, dep := range byKey[key].Deps {
				if _, err := tx.Exec(ctx, `insert into task_dependency(task_id,depends_on_task_id) values($1,$2)`,
					ids[key], ids[dep]); err != nil {
					return err
				}
			}
		}
		return AppendEvent(ctx, tx, tenantID, "plan", p.ID, "PlanCreated", actorID, "",
			map[string]any{"branch_id": branchID, "version": version, "tasks": len(specs), "order": order})
	})
	return p, err
}

func (s *Store) ApprovePlan(ctx context.Context, tenantID, planID, actorID string) (Plan, error) {
	var p Plan
	err := s.WithTx(ctx, func(tx pgx.Tx) error {
		var status, branchID string
		if err := tx.QueryRow(ctx, `select status,branch_id from plan where id=$1 and tenant_id=$2 for update`, planID, tenantID).
			Scan(&status, &branchID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return db.ErrNotFound
			}
			return err
		}
		if status != "draft" {
			return fmt.Errorf("plan must be draft to approve (status %s)", status)
		}
		// The branch contract must be locked before any execution.
		var contractStatus string
		if err := tx.QueryRow(ctx, `select c.status from experiment_branch b join experiment_contract c on c.id=b.contract_id where b.id=$1`, branchID).Scan(&contractStatus); err != nil {
			return err
		}
		if contractStatus != "locked" {
			return fmt.Errorf("contract must be locked before plan approval (status %s)", contractStatus)
		}
		if _, err := tx.Exec(ctx, `update plan set status='approved' where id=$1`, planID); err != nil {
			return err
		}
		if err := refreshReadyTx(ctx, tx, planID); err != nil {
			return err
		}
		if err := AppendEvent(ctx, tx, tenantID, "plan", planID, "PlanApproved", actorID, "", map[string]any{}); err != nil {
			return err
		}
		var err error
		p, err = scanPlan(tx.QueryRow(ctx, `select id,branch_id,version,status,note,created_at from plan where id=$1`, planID))
		return err
	})
	return p, err
}

func scanPlan(row pgx.Row) (Plan, error) {
	var p Plan
	err := row.Scan(&p.ID, &p.BranchID, &p.Version, &p.Status, &p.Note, &p.CreatedAt)
	return p, err
}

func (s *Store) GetPlan(ctx context.Context, tenantID, planID string) (PlanDetail, error) {
	var d PlanDetail
	p, err := scanPlan(s.Pool.QueryRow(ctx, `select id,branch_id,version,status,note,created_at from plan where tenant_id=$1 and id=$2`, tenantID, planID))
	if errors.Is(err, pgx.ErrNoRows) {
		return d, db.ErrNotFound
	}
	if err != nil {
		return d, err
	}
	d.Plan = p
	rows, err := s.Pool.Query(ctx, `select `+taskCols+` from task where plan_id=$1`, planID)
	if err != nil {
		return d, err
	}
	defer rows.Close()
	d.Tasks = []Task{}
	idToKey := map[string]string{}
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return d, err
		}
		d.Tasks = append(d.Tasks, t)
		idToKey[t.ID] = t.Key
	}
	if err := rows.Err(); err != nil {
		return d, err
	}
	d.Deps = map[string][]string{}
	depRows, err := s.Pool.Query(ctx, `select task_id,depends_on_task_id from task_dependency where task_id in (select id from task where plan_id=$1)`, planID)
	if err != nil {
		return d, err
	}
	defer depRows.Close()
	for depRows.Next() {
		var a, b string
		if err := depRows.Scan(&a, &b); err != nil {
			return d, err
		}
		d.Deps[idToKey[a]] = append(d.Deps[idToKey[a]], idToKey[b])
	}
	return d, depRows.Err()
}

func refreshReadyTx(ctx context.Context, tx pgx.Tx, planID string) error {
	// Tasks with a failed/blocked/cancelled dependency are blocked, not ready.
	if _, err := tx.Exec(ctx, `update task t set status='blocked', updated_at=now()
		where t.plan_id=$1 and t.status in ('pending','ready') and exists (
			select 1 from task_dependency d join task p on p.id=d.depends_on_task_id
			where d.task_id=t.id and p.status in ('failed','blocked','cancelled'))`, planID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `update task t set status='ready', updated_at=now()
		where t.plan_id=$1 and t.status='pending' and not exists (
			select 1 from task_dependency d join task p on p.id=d.depends_on_task_id
			where d.task_id=t.id and p.status <> 'succeeded')`, planID)
	return err
}

func (s *Store) RefreshReady(ctx context.Context, planID string) error {
	return s.WithTx(ctx, func(tx pgx.Tx) error { return refreshReadyTx(ctx, tx, planID) })
}

type Lease struct {
	ID           string    `json:"id"`
	WorkerID     string    `json:"worker_id"`
	TaskID       string    `json:"task_id"`
	RunID        string    `json:"run_id"`
	FencingToken int64     `json:"fencing_token"`
	Token        string    `json:"-"` // raw token returned once to the executor
	ExpiresAt    time.Time `json:"expires_at"`
}

type RunMeta struct {
	WorkerID        string
	CodeHash        string
	Environment     any
	Hardware        any
	ProtocolVersion string
	Command         string
}

type Run struct {
	ID              string          `json:"id"`
	TaskID          string          `json:"task_id"`
	TaskKey         string          `json:"task_key"`
	BranchID        string          `json:"branch_id"`
	Attempt         int             `json:"attempt"`
	Status          string          `json:"status"`
	Fence           int64           `json:"fence"`
	CodeHash        string          `json:"code_hash"`
	Environment     json.RawMessage `json:"environment"`
	Hardware        json.RawMessage `json:"hardware"`
	ProtocolVersion string          `json:"protocol_version"`
	Command         string          `json:"command"`
	ExitCode        *int            `json:"exit_code,omitempty"`
	ResultArtifact  *string         `json:"result_artifact_id,omitempty"`
	StdoutArtifact  *string         `json:"stdout_artifact_id,omitempty"`
	StderrArtifact  *string         `json:"stderr_artifact_id,omitempty"`
	Error           string          `json:"error"`
	StartedAt       time.Time       `json:"started_at"`
	FinishedAt      *time.Time      `json:"finished_at,omitempty"`
}

// AcquireReadyTask atomically reserves budget, claims a ready task with a
// fencing lease, and opens a run record. Any failure rolls the whole claim back.
func (s *Store) AcquireReadyTask(ctx context.Context, tenantID, planID, workerID string, ttl time.Duration, reserveMicros int64, meta RunMeta) (Task, Lease, error) {
	var task Task
	var lease Lease
	err := s.WithTx(ctx, func(tx pgx.Tx) error {
		var planStatus string
		var branchID string
		if err := tx.QueryRow(ctx, `select status,branch_id from plan where id=$1 and tenant_id=$2`, planID, tenantID).
			Scan(&planStatus, &branchID); err != nil {
			return err
		}
		if planStatus != "approved" {
			return fmt.Errorf("plan %s is not approved (status %s)", planID, planStatus)
		}
		if err := refreshReadyTx(ctx, tx, planID); err != nil {
			return err
		}
		row := tx.QueryRow(ctx, `select `+taskCols+` from task
			where plan_id=$1 and status='ready' order by priority desc, created_at limit 1 for update skip locked`, planID)
		t, err := scanTask(row)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNoReadyTask
		}
		if err != nil {
			return err
		}
		task = t
		var projectID string
		if err := tx.QueryRow(ctx, `select project_id from experiment_branch where id=$1`, branchID).Scan(&projectID); err != nil {
			return err
		}
		resID, err := reserveTx(ctx, tx, tenantID, projectID, t.ID, reserveMicros, "task:"+t.ID+":attempt:"+fmt.Sprint(t.Attempts+1))
		if err != nil {
			return err
		}
		newFence := t.Fence + 1
		if _, err := tx.Exec(ctx, `update task set status='running', attempts=attempts+1, fence=$2, updated_at=now() where id=$1`, t.ID, newFence); err != nil {
			return err
		}
		tokenRaw := make([]byte, 32)
		if _, err := rand.Read(tokenRaw); err != nil {
			return err
		}
		token := hex.EncodeToString(tokenRaw)
		sum := sha256.Sum256([]byte(token))
		var leaseID string
		if err := tx.QueryRow(ctx, `insert into worker_lease(tenant_id,worker_id,task_id,fencing_token,token_hash,expires_at)
			values($1,nullif($2,'')::uuid,$3,$4,$5,now()+make_interval(secs => $6)) returning id`,
			tenantID, workerID, t.ID, newFence, hex.EncodeToString(sum[:]), ttl.Seconds()).Scan(&leaseID); err != nil {
			return err
		}
		env, _ := json.Marshal(meta.Environment)
		hw, _ := json.Marshal(meta.Hardware)
		var runID string
		if err := tx.QueryRow(ctx, `insert into run(tenant_id,task_id,branch_id,attempt,worker_id,lease_id,fence,code_hash,
			environment,hardware,protocol_version,command)
			values($1,$2,$3,$4,nullif($5,'')::uuid,$6,$7,$8,$9,$10,$11,$12) returning id`,
			tenantID, t.ID, branchID, t.Attempts+1, workerID, leaseID, newFence, meta.CodeHash, env, hw,
			meta.ProtocolVersion, meta.Command).Scan(&runID); err != nil {
			return err
		}
		// Attach the reservation to the run's task; reservation ID is recorded
		// in the outbox payload for reconciliation.
		if err := AppendEvent(ctx, tx, tenantID, "task", t.ID, "TaskStarted", "", "",
			map[string]any{"run_id": runID, "fence": newFence, "reservation_id": resID, "reserved_micros": reserveMicros}); err != nil {
			return err
		}
		lease = Lease{ID: leaseID, WorkerID: workerID, TaskID: t.ID, RunID: runID, FencingToken: newFence, Token: token, ExpiresAt: time.Now().Add(ttl)}
		task.Status = "running"
		task.Attempts++
		task.Fence = newFence
		return nil
	})
	return task, lease, err
}

type RunResult struct {
	ExitCode   int
	CostMicros int64
	Result     any
	TaskOutput any
	Metrics    []Observation
	StdoutSHA  string
	StderrSHA  string
	ResultSHA  string
	Error      string
}

type Observation struct {
	MetricKey     string  `json:"metric_key"`
	MetricVersion string  `json:"metric_version"`
	Value         float64 `json:"value"`
	Unit          string  `json:"unit"`
	Trial         *int    `json:"trial,omitempty"`
	Provenance    any     `json:"provenance,omitempty"`
}

func leaseCheckTx(ctx context.Context, tx pgx.Tx, runID, token string) (run Run, task Task, leaseID string, reservationID string, err error) {
	var env, hw json.RawMessage
	var taskID string
	err = tx.QueryRow(ctx, `select r.id,r.task_id,r.branch_id,r.attempt,r.status,r.fence,r.code_hash,r.environment,
		r.hardware,r.protocol_version,r.command,r.exit_code,r.result_artifact_id,r.stdout_artifact_id,
		r.stderr_artifact_id,r.error,r.started_at,r.finished_at,l.id,l.token_hash,l.expires_at,l.state
		from run r join worker_lease l on l.id=r.lease_id where r.id=$1 for update of r,l`, runID).
		Scan(&run.ID, &taskID, &run.BranchID, &run.Attempt, &run.Status, &run.Fence, &run.CodeHash, &env,
			&hw, &run.ProtocolVersion, &run.Command, &run.ExitCode, &run.ResultArtifact, &run.StdoutArtifact,
			&run.StderrArtifact, &run.Error, &run.StartedAt, &run.FinishedAt, &leaseID, new(string), new(time.Time), new(string))
	if err != nil {
		return run, task, "", "", err
	}
	// Re-read lease security fields explicitly to avoid ambiguous scan ordering.
	var tokenHash, state string
	var expiresAt time.Time
	if err := tx.QueryRow(ctx, `select token_hash,expires_at,state from worker_lease where id=$1 for update`, leaseID).
		Scan(&tokenHash, &expiresAt, &state); err != nil {
		return run, task, "", "", err
	}
	sum := sha256.Sum256([]byte(token))
	if state != "active" || hex.EncodeToString(sum[:]) != tokenHash || time.Now().After(expiresAt) {
		return run, task, "", "", ErrLeaseInvalid
	}
	task, err = scanTask(tx.QueryRow(ctx, `select `+taskCols+` from task where id=$1 for update`, taskID))
	if err != nil {
		return run, task, "", "", err
	}
	if task.Fence != run.Fence {
		return run, task, "", "", ErrLeaseInvalid
	}
	// Find the held reservation for this task attempt.
	if err := tx.QueryRow(ctx, `select id from budget_reservation
		where idempotency_key=$1 and state='held' for update`,
		fmt.Sprintf("task:%s:attempt:%d", task.ID, run.Attempt)).Scan(&reservationID); err != nil {
		return run, task, "", "", err
	}
	return run, task, leaseID, reservationID, nil
}

// CompleteRun validates the fence/token, records immutable metrics and commits
// budget. A stale or expired lease is rejected.
func (s *Store) CompleteRun(ctx context.Context, tenantID, runID, token string, result RunResult) (Run, error) {
	var out Run
	err := s.WithTx(ctx, func(tx pgx.Tx) error {
		run, task, leaseID, reservationID, err := leaseCheckTx(ctx, tx, runID, token)
		if err != nil {
			return err
		}
		if run.Status != "running" {
			return fmt.Errorf("run %s is %s, cannot complete", runID, run.Status)
		}
		// Persist any artifacts by hash references.
		setStdout := result.StdoutSHA
		setStderr := result.StderrSHA
		setResult := result.ResultSHA
		var stdoutID, stderrID, resultID *string
		artifactID := func(sha, media string) (*string, error) {
			if sha == "" {
				return nil, nil
			}
			var id string
			if err := tx.QueryRow(ctx, `select id from artifact where tenant_id=$1 and sha256=$2`, tenantID, sha).Scan(&id); err != nil {
				return nil, fmt.Errorf("artifact %s not registered: %w", sha, err)
			}
			return &id, nil
		}
		if stdoutID, err = artifactID(setStdout, "text/plain"); err != nil {
			return err
		}
		if stderrID, err = artifactID(setStderr, "text/plain"); err != nil {
			return err
		}
		if resultID, err = artifactID(setResult, "application/json"); err != nil {
			return err
		}
		resRaw, err := json.Marshal(result.Result)
		if err != nil {
			return err
		}
		outRaw, err := json.Marshal(result.TaskOutput)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update run set status='succeeded', exit_code=$2, result_artifact_id=$3,
			stdout_artifact_id=$4, stderr_artifact_id=$5, finished_at=now(), error=$6,
			code_hash=code_hash where id=$1`,
			runID, result.ExitCode, resultID, stdoutID, stderrID, result.Error); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update task set status='succeeded', output=$2, updated_at=now() where id=$1`, task.ID, outRaw); err != nil {
			return err
		}
		for _, m := range result.Metrics {
			if m.Unit == "" || m.MetricKey == "" {
				return fmt.Errorf("metric observation requires key and unit")
			}
			if m.MetricVersion == "" {
				m.MetricVersion = "1"
			}
			var trial any
			if m.Trial != nil {
				trial = *m.Trial
			}
			prov, _ := json.Marshal(m.Provenance)
			if _, err := tx.Exec(ctx, `insert into metric_observation(tenant_id,run_id,metric_key,metric_version,value,unit,aggregation,trial,provenance)
				values($1,$2,$3,$4,$5,$6,'point',$7,$8)`,
				tenantID, runID, m.MetricKey, m.MetricVersion, m.Value, m.Unit, trial, prov); err != nil {
				return err
			}
		}
		if err := commitTx(ctx, tx, tenantID, reservationID, result.CostMicros); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update worker_lease set state='released' where id=$1`, leaseID); err != nil {
			return err
		}
		if err := AppendEvent(ctx, tx, tenantID, "run", runID, "RunCompleted", "", "",
			map[string]any{"task_id": task.ID, "attempt": run.Attempt, "metrics": len(result.Metrics), "cost_micros": result.CostMicros, "result": json.RawMessage(resRaw)}); err != nil {
			return err
		}
		out, err = scanRun(tx.QueryRow(ctx, `select `+runCols+` from run where id=$1`, runID))
		return err
	})
	return out, err
}

const runCols = `id,task_id,(select task_key from task t where t.id=task_id),branch_id,attempt,status,fence,code_hash,
environment,hardware,protocol_version,command,exit_code,result_artifact_id,stdout_artifact_id,stderr_artifact_id,
error,started_at,finished_at`

func scanRun(row pgx.Row) (Run, error) {
	var r Run
	err := row.Scan(&r.ID, &r.TaskID, &r.TaskKey, &r.BranchID, &r.Attempt, &r.Status, &r.Fence, &r.CodeHash,
		&r.Environment, &r.Hardware, &r.ProtocolVersion, &r.Command, &r.ExitCode, &r.ResultArtifact,
		&r.StdoutArtifact, &r.StderrArtifact, &r.Error, &r.StartedAt, &r.FinishedAt)
	return r, err
}

func (s *Store) GetRun(ctx context.Context, tenantID, runID string) (Run, error) {
	r, err := scanRun(s.Pool.QueryRow(ctx, `select `+runCols+` from run where tenant_id=$1 and id=$2`, tenantID, runID))
	if errors.Is(err, pgx.ErrNoRows) {
		return r, db.ErrNotFound
	}
	return r, err
}

func (s *Store) ListRuns(ctx context.Context, tenantID, planID string, limit int) ([]Run, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	q := `select ` + runCols + ` from run where tenant_id=$1`
	args := []any{tenantID}
	if planID != "" {
		q += ` and task_id in (select id from task where plan_id=$2)`
		args = append(args, planID)
	}
	q += fmt.Sprintf(` order by started_at desc limit $%d`, len(args)+1)
	args = append(args, limit)
	rows, err := s.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Run{}
	for rows.Next() {
		r, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// FailRun records a failed execution, releases budget and schedules a bounded
// retry when attempts remain.
func (s *Store) FailRun(ctx context.Context, tenantID, runID, token, message string, costMicros int64) (Run, error) {
	var out Run
	err := s.WithTx(ctx, func(tx pgx.Tx) error {
		run, task, leaseID, reservationID, err := leaseCheckTx(ctx, tx, runID, token)
		if err != nil {
			return err
		}
		if run.Status != "running" {
			return fmt.Errorf("run %s is %s", runID, run.Status)
		}
		if _, err := tx.Exec(ctx, `update run set status='failed', error=$2, exit_code=-1, finished_at=now() where id=$1`, runID, message); err != nil {
			return err
		}
		next := "ready"
		if task.Attempts >= task.MaxAttempts {
			next = "failed"
		}
		if _, err := tx.Exec(ctx, `update task set status=$2, updated_at=now() where id=$1`, task.ID, next); err != nil {
			return err
		}
		if err := releaseTx(ctx, tx, tenantID, reservationID, "execution failed: "+message); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `update worker_lease set state='released' where id=$1`, leaseID); err != nil {
			return err
		}
		if err := AppendEvent(ctx, tx, tenantID, "run", runID, "RunFailed", "", "",
			map[string]any{"task_id": task.ID, "error": message, "next_status": next}); err != nil {
			return err
		}
		out, err = scanRun(tx.QueryRow(ctx, `select `+runCols+` from run where id=$1`, runID))
		return err
	})
	return out, err
}

// ReapExpiredLeases marks stale runs uncertain, requeues tasks when attempts
// remain, and leaves held budget reserved-but-uncertain rather than silently
// refunding possible spend.
func (s *Store) ReapExpiredLeases(ctx context.Context, tenantID string, limit int) (int, error) {
	n := 0
	err := s.WithTx(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, `select l.id::text,r.id::text,t.id::text,t.attempts,t.retry_policy
			from worker_lease l join task t on t.id=l.task_id join run r on r.lease_id=l.id
			where l.tenant_id=$1 and l.state='active' and l.expires_at < now() limit $2 for update skip locked`, tenantID, limit)
		if err != nil {
			return err
		}
		type stale struct {
			leaseID, runID, taskID string
			attempts               int
			retry                  json.RawMessage
		}
		list := []stale{}
		for rows.Next() {
			var s stale
			if err := rows.Scan(&s.leaseID, &s.runID, &s.taskID, &s.attempts, &s.retry); err != nil {
				rows.Close()
				return err
			}
			list = append(list, s)
		}
		rows.Close()
		for _, s := range list {
			if _, err := tx.Exec(ctx, `update worker_lease set state='expired' where id=$1`, s.leaseID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `update run set status='uncertain', error='lease expired; outcome unknown', finished_at=now() where id=$1`, s.runID); err != nil {
				return err
			}
			next := "ready"
			if s.attempts >= maxAttempts(s.retry) {
				next = "failed"
			}
			if _, err := tx.Exec(ctx, `update task set status=$2, updated_at=now() where id=$1 and status='running'`, s.taskID, next); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `update budget_reservation set state='uncertain'
				where idempotency_key=$1 and state='held'`, fmt.Sprintf("task:%s:attempt:%d", s.taskID, s.attempts)); err != nil {
				return err
			}
			if err := AppendEvent(ctx, tx, tenantID, "worker_lease", s.leaseID, "LeaseExpired", "", "",
				map[string]any{"run_id": s.runID, "task_id": s.taskID}); err != nil {
				return err
			}
			n++
		}
		return nil
	})
	return n, err
}

// RegisterArtifact records a content-addressed artifact (bytes already written
// by the storage layer).
func (s *Store) RegisterArtifact(ctx context.Context, tenantID, sha string, size int64, media, key string, meta any) (string, error) {
	raw, _ := json.Marshal(meta)
	var id string
	err := s.Pool.QueryRow(ctx, `insert into artifact(tenant_id,sha256,size_bytes,media_type,storage_key,meta)
		values($1,$2,$3,$4,$5,$6)
		on conflict (tenant_id,sha256) do update set media_type=excluded.media_type
		returning id`, tenantID, sha, size, media, key, raw).Scan(&id)
	return id, err
}

func (s *Store) GetArtifactPath(ctx context.Context, tenantID, id string) (string, string, int64, error) {
	var key, media string
	var size int64
	err := s.Pool.QueryRow(ctx, `select storage_key,media_type,size_bytes from artifact where tenant_id=$1 and id=$2`, tenantID, id).
		Scan(&key, &media, &size)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", 0, db.ErrNotFound
	}
	return key, media, size, err
}
