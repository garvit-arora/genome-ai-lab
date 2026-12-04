package store

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/ailab/researchos/internal/claims"
	"github.com/ailab/researchos/internal/db"
	"github.com/jackc/pgx/v5"
)

type Claim struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	ProjectID      *string   `json:"project_id,omitempty"`
	PublicationID  *string   `json:"publication_id,omitempty"`
	Origin         string    `json:"origin"`
	Statement      string    `json:"statement"`
	Classification string    `json:"classification"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

type ClaimVersion struct {
	ID         string          `json:"id"`
	Version    int             `json:"version"`
	Statement  string          `json:"statement"`
	Structured json.RawMessage `json:"structured"`
	SpanID     *string         `json:"source_span_id,omitempty"`
	Confidence *float64        `json:"confidence,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
}

// CreateClaim inserts a claim with version 1 and an exact span reference when
// available. Claims are untrusted candidates until reviewed and locked.
func (s *Store) CreateClaim(ctx context.Context, tenantID string, projectID, publicationID *string, origin, statement, classification, actorID string, structured any, spanID *string, confidence *float64) (Claim, error) {
	if classification == "" {
		classification = "underspecified"
	}
	raw, err := json.Marshal(structured)
	if err != nil {
		return Claim{}, err
	}
	var c Claim
	err = s.WithTx(ctx, func(tx pgx.Tx) error {
		if projectID != nil {
			if err := scopeTenant(ctx, tx, "project", *projectID, tenantID); err != nil {
				return err
			}
		}
		if publicationID != nil {
			if err := scopeTenant(ctx, tx, "publication", *publicationID, tenantID); err != nil {
				return err
			}
		}
		err := tx.QueryRow(ctx, `insert into claim(tenant_id,project_id,publication_id,origin,statement,classification,created_by)
			values($1,$2,$3,$4,$5,$6,nullif($7,'')::uuid)
			returning id,tenant_id,project_id,publication_id,origin,statement,classification,status,created_at`,
			tenantID, projectID, publicationID, origin, statement, classification, actorID).
			Scan(&c.ID, &c.TenantID, &c.ProjectID, &c.PublicationID, &c.Origin, &c.Statement, &c.Classification, &c.Status, &c.CreatedAt)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `insert into claim_version(claim_id,version,statement,structured,source_span_id,confidence,created_by)
			values($1,1,$2,$3,$4,$5,nullif($6,'')::uuid)`, c.ID, statement, raw, spanID, confidence, actorID); err != nil {
			return err
		}
		if publicationID != nil {
			if _, err := tx.Exec(ctx, `insert into research_graph_edge(tenant_id,src_type,src_id,rel,dst_type,dst_id,provenance)
				values($1,'claim',$2,'ASSERTS','publication',$3,'{"extractor":"deterministic-numeric/v1"}'::jsonb)`, tenantID, c.ID, *publicationID); err != nil {
				return err
			}
		}
		return AppendEvent(ctx, tx, tenantID, "claim", c.ID, "ClaimCreated", actorID, "",
			map[string]any{"origin": origin, "classification": classification, "span_id": spanID})
	})
	return c, err
}

func (s *Store) AddClaimVersion(ctx context.Context, tenantID, claimID, actorID string, structured any, spanID *string, confidence *float64) (ClaimVersion, error) {
	raw, err := json.Marshal(structured)
	if err != nil {
		return ClaimVersion{}, err
	}
	var v ClaimVersion
	err = s.WithTx(ctx, func(tx pgx.Tx) error {
		var status string
		var version int
		var statement string
		err := tx.QueryRow(ctx, `select status,statement from claim where id=$1 and tenant_id=$2 for update`, claimID, tenantID).
			Scan(&status, &statement)
		if errors.Is(err, pgx.ErrNoRows) {
			return db.ErrNotFound
		}
		if err != nil {
			return err
		}
		if status == "locked" {
			return fmt.Errorf("claim %s is locked; fork a new claim version explicitly", claimID)
		}
		if err := tx.QueryRow(ctx, `select coalesce(max(version),0)+1 from claim_version where claim_id=$1`, claimID).Scan(&version); err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `insert into claim_version(claim_id,version,statement,structured,source_span_id,confidence,created_by)
			values($1,$2,$3,$4,$5,$6,nullif($7,'')::uuid)
			returning id,version,statement,structured,source_span_id,confidence,created_at`,
			claimID, version, statement, raw, spanID, confidence, actorID).
			Scan(&v.ID, &v.Version, &v.Statement, &v.Structured, &v.SpanID, &v.Confidence, &v.CreatedAt)
		if err != nil {
			return err
		}
		return AppendEvent(ctx, tx, tenantID, "claim", claimID, "ClaimVersionAdded", actorID, "", map[string]any{"version": version})
	})
	return v, err
}

func scanClaim(row pgx.Row) (Claim, error) {
	var c Claim
	err := row.Scan(&c.ID, &c.TenantID, &c.ProjectID, &c.PublicationID, &c.Origin, &c.Statement, &c.Classification, &c.Status, &c.CreatedAt)
	return c, err
}

const claimCols = `id,tenant_id,project_id,publication_id,origin,statement,classification,status,created_at`

func (s *Store) ListClaims(ctx context.Context, tenantID, projectID string, limit int) ([]Claim, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	q := `select ` + claimCols + ` from claim where tenant_id=$1`
	args := []any{tenantID}
	if projectID != "" {
		q += ` and project_id=$2`
		args = append(args, projectID)
	}
	q += ` order by created_at desc limit $` + fmt.Sprint(len(args)+1)
	args = append(args, limit)
	rows, err := s.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Claim{}
	for rows.Next() {
		c, err := scanClaim(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) GetClaim(ctx context.Context, tenantID, id string) (Claim, []ClaimVersion, error) {
	c, err := scanClaim(s.Pool.QueryRow(ctx, `select `+claimCols+` from claim where tenant_id=$1 and id=$2`, tenantID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return c, nil, db.ErrNotFound
	}
	if err != nil {
		return c, nil, err
	}
	rows, err := s.Pool.Query(ctx, `select id,version,statement,structured,source_span_id,confidence,created_at
		from claim_version where claim_id=$1 order by version`, id)
	if err != nil {
		return c, nil, err
	}
	defer rows.Close()
	vs := []ClaimVersion{}
	for rows.Next() {
		var v ClaimVersion
		if err := rows.Scan(&v.ID, &v.Version, &v.Statement, &v.Structured, &v.SpanID, &v.Confidence, &v.CreatedAt); err != nil {
			return c, nil, err
		}
		vs = append(vs, v)
	}
	return c, vs, rows.Err()
}

// TransitionClaim applies an explicit reviewed/locked/rejected transition.
func (s *Store) TransitionClaim(ctx context.Context, tenantID, claimID, actorID, action string) (Claim, error) {
	var c Claim
	err := s.WithTx(ctx, func(tx pgx.Tx) error {
		var status string
		if err := tx.QueryRow(ctx, `select status from claim where id=$1 and tenant_id=$2 for update`, claimID, tenantID).Scan(&status); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return db.ErrNotFound
			}
			return err
		}
		next := ""
		switch action {
		case "review":
			if status != "draft" {
				return fmt.Errorf("cannot review claim in status %s", status)
			}
			next = "reviewed"
		case "lock":
			if status != "reviewed" {
				return fmt.Errorf("claim must be reviewed before lock (status %s)", status)
			}
			next = "locked"
		case "reject":
			if status == "locked" {
				return fmt.Errorf("locked claims are immutable; create a new claim")
			}
			next = "rejected"
		default:
			return fmt.Errorf("unknown claim action %s", action)
		}
		if _, err := tx.Exec(ctx, `update claim set status=$2 where id=$1`, claimID, next); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `insert into approval(tenant_id,subject_type,subject_id,decision,actor_id,note)
			values($1,'claim',$2,$3,$4,$5)`, tenantID, claimID, map[bool]string{true: "approved", false: "rejected"}[next != "rejected"], actorID, action); err != nil {
			return err
		}
		if err := AppendEvent(ctx, tx, tenantID, "claim", claimID, "Claim"+next, actorID, "", map[string]any{"from": status, "to": next}); err != nil {
			return err
		}
		var scanErr error
		c, scanErr = scanClaim(tx.QueryRow(ctx, `select `+claimCols+` from claim where id=$1`, claimID))
		return scanErr
	})
	return c, err
}

// Contract is a versioned, locked experiment specification.
type Contract struct {
	ID         string          `json:"id"`
	TenantID   string          `json:"tenant_id"`
	ProjectID  string          `json:"project_id"`
	ClaimID    *string         `json:"claim_id,omitempty"`
	Version    int             `json:"version"`
	Status     string          `json:"status"`
	Spec       json.RawMessage `json:"spec"`
	SpecHash   string          `json:"spec_hash"`
	ParentID   *string         `json:"parent_contract_id,omitempty"`
	CreatedBy  *string         `json:"created_by,omitempty"`
	ApprovedBy *string         `json:"approved_by,omitempty"`
	ApprovedAt *time.Time      `json:"approved_at,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
}

func (s *Store) CreateContract(ctx context.Context, tenantID, projectID string, claimID *string, spec claims.ContractSpec, actorID string) (Contract, error) {
	if err := claims.ValidateContract(spec); err != nil {
		return Contract{}, err
	}
	raw, err := claims.CanonicalJSON(spec)
	if err != nil {
		return Contract{}, err
	}
	sum := sha256.Sum256(raw)
	var c Contract
	err = s.WithTx(ctx, func(tx pgx.Tx) error {
		if err := scopeTenant(ctx, tx, "project", projectID, tenantID); err != nil {
			return err
		}
		var version int
		var parent *string
		err := tx.QueryRow(ctx, `select coalesce(max(version),0)+1,
			(select id::text from experiment_contract where project_id=$1 order by version desc limit 1)
			from experiment_contract where project_id=$1`, projectID).Scan(&version, &parent)
		if err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `insert into experiment_contract(tenant_id,project_id,claim_id,version,spec,spec_hash,parent_contract_id,created_by)
			values($1,$2,$3,$4,$5,$6,$7,nullif($8,'')::uuid)
			returning id,tenant_id,project_id,claim_id,version,status,spec,spec_hash,parent_contract_id,created_by,approved_by,approved_at,created_at`,
			tenantID, projectID, claimID, version, raw, hex.EncodeToString(sum[:]), parent, actorID).
			Scan(&c.ID, &c.TenantID, &c.ProjectID, &c.ClaimID, &c.Version, &c.Status, &c.Spec, &c.SpecHash,
				&c.ParentID, &c.CreatedBy, &c.ApprovedBy, &c.ApprovedAt, &c.CreatedAt)
		if err != nil {
			return err
		}
		return AppendEvent(ctx, tx, tenantID, "contract", c.ID, "ContractDrafted", actorID, "",
			map[string]any{"version": version, "spec_hash": c.SpecHash})
	})
	return c, err
}

const contractCols = `id,tenant_id,project_id,claim_id,version,status,spec,spec_hash,parent_contract_id,
created_by,approved_by,approved_at,created_at`

func scanContract(row pgx.Row) (Contract, error) {
	var c Contract
	err := row.Scan(&c.ID, &c.TenantID, &c.ProjectID, &c.ClaimID, &c.Version, &c.Status, &c.Spec, &c.SpecHash,
		&c.ParentID, &c.CreatedBy, &c.ApprovedBy, &c.ApprovedAt, &c.CreatedAt)
	return c, err
}

func (s *Store) GetContract(ctx context.Context, tenantID, id string) (Contract, error) {
	c, err := scanContract(s.Pool.QueryRow(ctx, `select `+contractCols+` from experiment_contract where tenant_id=$1 and id=$2`, tenantID, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return c, db.ErrNotFound
	}
	return c, err
}

func (s *Store) ListContracts(ctx context.Context, tenantID, projectID string) ([]Contract, error) {
	q := `select ` + contractCols + ` from experiment_contract where tenant_id=$1`
	args := []any{tenantID}
	if projectID != "" {
		q += ` and project_id=$2`
		args = append(args, projectID)
	}
	q += ` order by created_at desc`
	rows, err := s.Pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Contract{}
	for rows.Next() {
		c, err := scanContract(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) TransitionContract(ctx context.Context, tenantID, contractID, actorID, action string) (Contract, error) {
	var out Contract
	err := s.WithTx(ctx, func(tx pgx.Tx) error {
		var status string
		var createdBy *string
		var specHash string
		if err := tx.QueryRow(ctx, `select status,created_by,spec_hash from experiment_contract
			where id=$1 and tenant_id=$2 for update`, contractID, tenantID).Scan(&status, &createdBy, &specHash); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return db.ErrNotFound
			}
			return err
		}
		var next string
		switch action {
		case "review":
			if status != "draft" {
				return fmt.Errorf("cannot review contract in status %s", status)
			}
			next = "reviewed"
		case "approve":
			if status != "reviewed" {
				return fmt.Errorf("contract must be reviewed before approval (status %s)", status)
			}
			if createdBy != nil && *createdBy == actorID {
				return fmt.Errorf("separation of duties: approver must differ from contract author")
			}
			next = "approved"
		case "lock":
			if status != "approved" {
				return fmt.Errorf("contract must be approved before lock (status %s)", status)
			}
			next = "locked"
		default:
			return fmt.Errorf("unknown contract action %s", action)
		}
		if next == "approved" {
			if _, err := tx.Exec(ctx, `update experiment_contract set status=$2, approved_by=$3, approved_at=now() where id=$1`, contractID, next, actorID); err != nil {
				return err
			}
		} else {
			if _, err := tx.Exec(ctx, `update experiment_contract set status=$2 where id=$1`, contractID, next); err != nil {
				return err
			}
		}
		if next == "approved" || next == "lock" {
			if _, err := tx.Exec(ctx, `insert into approval(tenant_id,subject_type,subject_id,decision,actor_id,note)
				values($1,'contract',$2,'approved',$3,$4)`, tenantID, contractID, actorID, next); err != nil {
				return err
			}
		}
		if err := AppendEvent(ctx, tx, tenantID, "contract", contractID, "Contract"+next, actorID, "",
			map[string]any{"from": status, "to": next, "spec_hash": specHash}); err != nil {
			return err
		}
		var err error
		out, err = scanContract(tx.QueryRow(ctx, `select `+contractCols+` from experiment_contract where id=$1`, contractID))
		return err
	})
	return out, err
}
