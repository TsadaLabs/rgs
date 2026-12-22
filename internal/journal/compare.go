package journal

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Each comparator is bound to the single operator owning the simulator DB.
type Comparator struct {
	DB, Ledger *pgxpool.Pool
	Operator   string
}
type record struct {
	ID, Round, Action, Currency, Amount, Status, Reference string
	At                                                     time.Time
}

func collect(rows pgx.Rows, err error) (map[string]record, error) {
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]record{}
	for rows.Next() {
		var r record
		if err = rows.Scan(&r.ID, &r.Round, &r.Action, &r.Currency, &r.Amount, &r.Status, &r.At, &r.Reference); err != nil {
			return nil, err
		}
		out[r.ID] = r
	}
	return out, rows.Err()
}
func reason(a, b record) string {
	switch {
	case a.ID == "":
		return "missing in RGS"
	case b.ID == "":
		return "missing in wallet"
	case a.Amount != b.Amount:
		return "amount"
	case a.Currency != b.Currency:
		return "currency"
	case a.Status != b.Status:
		return "status"
	case a.Reference != b.Reference:
		return "reference"
	case a.Round != b.Round || a.Action != b.Action:
		return "intent"
	case a.Status == "rejected" && a.Action != "bet":
		return "credit rejected"
	case a.Status == "pending":
		return "pending"
	}
	return ""
}

// Include both sides of the boundary. A debit reserved before midnight
// and posted after midnight must match by ID on either day's recheck.
func (c Comparator) Compare(ctx context.Context, actor string, a, b time.Time) error {
	if !a.Before(b) || b.Sub(a) > 31*24*time.Hour {
		return Invalid
	}
	tx, err := c.DB.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext($1))", c.Operator); err != nil {
		return err
	}
	const remote = `SELECT transaction_id,round_id,action,request->>'currency',request->>'amount',receipt->>'status',created_at,coalesce(receipt->>'operator_transaction_id','') FROM entries `
	right, err := collect(c.Ledger.Query(ctx, remote+`WHERE created_at>=$1 AND created_at<$2 AND round_id NOT LIKE 'check-%'`, a, b))
	if err != nil {
		return err
	}
	ids := []string{}
	for id := range right {
		ids = append(ids, id)
	}
	left, err := collect(tx.Query(ctx, `SELECT transaction_id,round_id,action,currency,amount,status,created_at,coalesce(operator_transaction_id,'') FROM (`+source+` AND ((o.created_at>=$2 AND o.created_at<$3) OR o.id=ANY($4))) j`, c.Operator, a, b, ids))
	if err != nil {
		return err
	}
	var missing []string
	for id := range left {
		if _, ok := right[id]; !ok {
			missing = append(missing, id)
			ids = append(ids, id)
		}
	}
	if len(missing) > 0 {
		extra, err := collect(c.Ledger.Query(ctx, remote+"WHERE transaction_id=ANY($1)", missing))
		if err != nil {
			return err
		}
		for id, r := range extra {
			right[id] = r
		}
	}
	batch := &pgx.Batch{}
	for _, id := range ids {
		why := reason(left[id], right[id])
		if why == "" {
			continue
		}
		batch.Queue(`INSERT INTO cases(operator,operation,reason) VALUES($1,$2,$3)
 ON CONFLICT(operator,operation) DO UPDATE SET resolved=false,reason=excluded.reason,checked_at=clock_timestamp()`, c.Operator, id, why)
	}
	if _, err = tx.Exec(ctx, `UPDATE cases SET resolved=true,checked_at=clock_timestamp() WHERE operator=$1 AND operation=ANY($2) AND NOT resolved`, c.Operator, ids); err != nil {
		return err
	}
	if err = tx.SendBatch(ctx, batch).Close(); err != nil {
		return err
	}
	if err = Audit(ctx, tx, actor, c.Operator, "compare", a.UTC().Format(time.RFC3339Nano), b.UTC().Format(time.RFC3339Nano)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func Audit(ctx context.Context, tx pgx.Tx, actor, op, action, target, reason string) error {
	_, err := tx.Exec(ctx, "INSERT INTO audit(actor,operator,action,target,reason) VALUES($1,$2,$3,$4,$5)", actor, op, action, target, reason)
	return err
}
