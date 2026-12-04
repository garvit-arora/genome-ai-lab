package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ailab/researchos/internal/db"
	"github.com/jackc/pgx/v5"
)

var (
	ErrInsufficientBudget = errors.New("insufficient budget")
	ErrReservationState   = errors.New("reservation state conflict")
)

type BudgetAccount struct {
	ID              string `json:"id"`
	ProjectID       string `json:"project_id"`
	Currency        string `json:"currency"`
	HardCapMicros   int64  `json:"hard_cap_micros"`
	ReservedMicros  int64  `json:"reserved_micros"`
	SpentMicros     int64  `json:"spent_micros"`
	AvailableMicros int64  `json:"available_micros"`
}

type Reservation struct {
	ID             string    `json:"id"`
	AccountID      string    `json:"account_id"`
	TaskID         *string   `json:"task_id,omitempty"`
	AmountMicros   int64     `json:"amount_micros"`
	State          string    `json:"state"`
	IdempotencyKey string    `json:"idempotency_key"`
	CreatedAt      time.Time `json:"created_at"`
}

func (s *Store) EnsureBudgetAccount(ctx context.Context, tenantID, projectID string, capMicros int64) (BudgetAccount, error) {
	var a BudgetAccount
	err := s.Pool.QueryRow(ctx, `insert into budget_account(tenant_id,project_id,hard_cap_micros)
		values($1,$2,$3)
		on conflict (project_id,currency) do update set hard_cap_micros=greatest(budget_account.hard_cap_micros, excluded.hard_cap_micros)
		returning id,project_id,currency,hard_cap_micros,reserved_micros,spent_micros,
			hard_cap_micros-reserved_micros-spent_micros`,
		tenantID, projectID, capMicros).
		Scan(&a.ID, &a.ProjectID, &a.Currency, &a.HardCapMicros, &a.ReservedMicros, &a.SpentMicros, &a.AvailableMicros)
	return a, err
}

func (s *Store) GetBudgetAccount(ctx context.Context, tenantID, projectID string) (BudgetAccount, error) {
	var a BudgetAccount
	err := s.Pool.QueryRow(ctx, `select id,project_id,currency,hard_cap_micros,reserved_micros,spent_micros,
		hard_cap_micros-reserved_micros-spent_micros from budget_account where tenant_id=$1 and project_id=$2`,
		tenantID, projectID).
		Scan(&a.ID, &a.ProjectID, &a.Currency, &a.HardCapMicros, &a.ReservedMicros, &a.SpentMicros, &a.AvailableMicros)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, db.ErrNotFound
	}
	return a, err
}

// reserveTx atomically reserves funds. It fails closed on unknown accounts,
// negative amounts, over-cap requests and duplicate idempotency keys.
func reserveTx(ctx context.Context, tx pgx.Tx, tenantID, projectID, taskID string, amount int64, idemKey string) (string, error) {
	if amount < 0 {
		return "", fmt.Errorf("negative reservation")
	}
	var accountID string
	err := tx.QueryRow(ctx, `select id from budget_account where tenant_id=$1 and project_id=$2 for update`, tenantID, projectID).Scan(&accountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", fmt.Errorf("%w: no budget account for project", ErrInsufficientBudget)
	}
	if err != nil {
		return "", err
	}
	var reserved, spent, cap int64
	if err := tx.QueryRow(ctx, `select reserved_micros,spent_micros,hard_cap_micros from budget_account where id=$1`, accountID).
		Scan(&reserved, &spent, &cap); err != nil {
		return "", err
	}
	if reserved+spent+amount > cap {
		return "", fmt.Errorf("%w: need %d, available %d", ErrInsufficientBudget, amount, cap-reserved-spent)
	}
	var existingID string
	var existingAmount int64
	err = tx.QueryRow(ctx, `select id,amount_micros from budget_reservation where idempotency_key=$1`, idemKey).Scan(&existingID, &existingAmount)
	if err == nil {
		if existingAmount != amount {
			return "", fmt.Errorf("%w: idempotency key reused with different amount", ErrReservationState)
		}
		return existingID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	var resID string
	if err := tx.QueryRow(ctx, `insert into budget_reservation(account_id,task_id,amount_micros,idempotency_key,expires_at)
		values($1,nullif($2,'')::uuid,$3,$4,now()+interval '1 hour') returning id`,
		accountID, taskID, amount, idemKey).Scan(&resID); err != nil {
		return "", err
	}
	var newReserved int64
	if err := tx.QueryRow(ctx, `update budget_account set reserved_micros=reserved_micros+$2 where id=$1
		returning reserved_micros`, accountID, amount).Scan(&newReserved); err != nil {
		return "", err
	}
	var ledgerID int64
	if err := tx.QueryRow(ctx, `insert into budget_ledger(tenant_id,account_id,reservation_id,kind,amount_micros,
		balance_after_micros,reserved_after_micros,idempotency_key,note)
		values($1,$2,$3,'reserve',$4,$5,$6,$7,$8) returning id`,
		tenantID, accountID, resID, amount, cap-newReserved-spent, newReserved, "reserve:"+idemKey, "task reservation").
		Scan(&ledgerID); err != nil {
		return "", err
	}
	return resID, nil
}

// commitTx reconciles a held reservation with actual spend. Actual spend above
// the reserved upper bound is rejected (a new reservation is required), and the
// unused remainder is released.
func commitTx(ctx context.Context, tx pgx.Tx, tenantID, reservationID string, actual int64) error {
	var accountID string
	var amount int64
	var state string
	if err := tx.QueryRow(ctx, `select account_id,amount_micros,state from budget_reservation where id=$1 for update`, reservationID).
		Scan(&accountID, &amount, &state); err != nil {
		return err
	}
	if state == "committed" {
		return nil // idempotent
	}
	if state != "held" {
		return fmt.Errorf("%w: reservation is %s", ErrReservationState, state)
	}
	if actual < 0 || actual > amount {
		return fmt.Errorf("actual spend %d outside reserved bound %d", actual, amount)
	}
	var reserved, spent, cap int64
	if err := tx.QueryRow(ctx, `select reserved_micros,spent_micros,hard_cap_micros from budget_account where id=$1 for update`, accountID).
		Scan(&reserved, &spent, &cap); err != nil {
		return err
	}
	newReserved := reserved - amount
	newSpent := spent + actual
	if _, err := tx.Exec(ctx, `update budget_account set reserved_micros=$2, spent_micros=$3 where id=$1`, accountID, newReserved, newSpent); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `update budget_reservation set state='committed' where id=$1`, reservationID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `insert into budget_ledger(tenant_id,account_id,reservation_id,kind,amount_micros,
		balance_after_micros,reserved_after_micros,idempotency_key,note)
		values($1,$2,$3,'commit',$4,$5,$6,$7,$8)`,
		tenantID, accountID, reservationID, actual, cap-newReserved-newSpent, newReserved,
		"commit:"+reservationID, fmt.Sprintf("reserved=%d released=%d", amount, amount-actual)); err != nil {
		return err
	}
	return nil
}

func releaseTx(ctx context.Context, tx pgx.Tx, tenantID, reservationID, note string) error {
	var accountID string
	var amount int64
	var state string
	if err := tx.QueryRow(ctx, `select account_id,amount_micros,state from budget_reservation where id=$1 for update`, reservationID).
		Scan(&accountID, &amount, &state); err != nil {
		return err
	}
	if state == "released" || state == "committed" {
		return nil
	}
	var reserved, spent, cap int64
	if err := tx.QueryRow(ctx, `select reserved_micros,spent_micros,hard_cap_micros from budget_account where id=$1 for update`, accountID).
		Scan(&reserved, &spent, &cap); err != nil {
		return err
	}
	newReserved := reserved - amount
	if newReserved < 0 {
		return fmt.Errorf("reserved balance underflow")
	}
	if _, err := tx.Exec(ctx, `update budget_account set reserved_micros=$2 where id=$1`, accountID, newReserved); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `update budget_reservation set state='released' where id=$1`, reservationID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `insert into budget_ledger(tenant_id,account_id,reservation_id,kind,amount_micros,
		balance_after_micros,reserved_after_micros,idempotency_key,note)
		values($1,$2,$3,'release',$4,$5,$6,$7,$8)`,
		tenantID, accountID, reservationID, amount, cap-newReserved-spent, newReserved,
		"release:"+reservationID, note)
	return err
}

// LedgerEntry is an immutable accounting record exposed to the UI.
type LedgerEntry struct {
	ID            int64     `json:"id"`
	Kind          string    `json:"kind"`
	AmountMicros  int64     `json:"amount_micros"`
	BalanceAfter  int64     `json:"balance_after_micros"`
	ReservedAfter int64     `json:"reserved_after_micros"`
	Note          string    `json:"note"`
	CreatedAt     time.Time `json:"created_at"`
}

func (s *Store) ListLedger(ctx context.Context, tenantID, projectID string, limit int) ([]LedgerEntry, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.Pool.Query(ctx, `select l.id,l.kind,l.amount_micros,l.balance_after_micros,l.reserved_after_micros,l.note,l.created_at
		from budget_ledger l join budget_account a on a.id=l.account_id
		where l.tenant_id=$1 and a.project_id=$2 order by l.id desc limit $3`, tenantID, projectID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []LedgerEntry{}
	for rows.Next() {
		var e LedgerEntry
		if err := rows.Scan(&e.ID, &e.Kind, &e.AmountMicros, &e.BalanceAfter, &e.ReservedAfter, &e.Note, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
