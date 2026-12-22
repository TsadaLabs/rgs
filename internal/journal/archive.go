package journal

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ArchiveMonth moves a bounded batch of finished attempts to a UTC partition.
// No changes to commands, receipts, packages or the unique transaction IDs.
// It is explicit maintenance, never run on the request or startup path.
func ArchiveMonth(ctx context.Context, db *pgxpool.Pool, month time.Time, limit int) (int64, error) {
	start := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	if !month.Equal(start) || end.After(time.Now().UTC().Add(-time.Hour)) || start.Year() < 2000 || limit < 1 || limit > 10000 {
		return 0, errors.New("expected a completed UTC month and batch of 1..10000")
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(context.Background())
	if _, err = tx.Exec(ctx, "SET LOCAL lock_timeout='2s'; SELECT pg_advisory_xact_lock(42107902)"); err != nil {
		return 0, err
	}
	// All SQL fragments below are numeric date components, never user strings.
	name := "archived_attempts_" + start.Format("200601")
	var exists bool
	if err = tx.QueryRow(ctx, "SELECT to_regclass($1) IS NOT NULL", name).Scan(&exists); err != nil {
		return 0, err
	}
	if !exists {
		ddl := fmt.Sprintf("CREATE TABLE %s PARTITION OF archived_attempts FOR VALUES FROM ('%s') TO ('%s')", name, start.Format(time.RFC3339), end.Format(time.RFC3339))
		if _, err = tx.Exec(ctx, ddl); err != nil {
			return 0, err
		}
	}
	tag, err := tx.Exec(ctx, `WITH batch AS (
 SELECT a.operation,a.attempt FROM delivery_attempts a JOIN wallet_operations o ON o.id=a.operation JOIN rounds r ON r.id=o.round_id
 WHERE a.finished_at>=$1 AND a.finished_at<$2 AND a.result IS NOT NULL
 AND r.status IN ('CLOSED','REFUNDED','REJECTED') AND o.status<>'pending'
 AND NOT EXISTS(SELECT FROM cases c WHERE c.operator=r.operator AND c.operation=o.id AND NOT c.resolved)
 ORDER BY a.finished_at,a.operation,a.attempt LIMIT $3 FOR UPDATE OF a SKIP LOCKED
 ), moved AS (
 DELETE FROM delivery_attempts a USING batch b WHERE a.operation=b.operation AND a.attempt=b.attempt RETURNING a.*
 ) INSERT INTO archived_attempts SELECT * FROM moved`, start, end, limit)
	if err != nil {
		return 0, err
	}
	if err = tx.Commit(ctx); err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
