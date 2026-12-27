package migrations

import (
	"context"
	_ "embed"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed 001_core.sql
var core string

//go:embed 002_recovery.sql
var recovery string

//go:embed 003_onboarding.sql
var onboarding string

//go:embed 004_history.sql
var history string

//go:embed 005_publish.sql
var publish string

//go:embed 006_catalog.sql
var catalog string

//go:embed 007_navigation.sql
var navigation string

//go:embed 008_studios.sql
var studios string

func Apply(ctx context.Context, db *pgxpool.Pool) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(42107901);
 CREATE TABLE IF NOT EXISTS rgs_migrations (version int PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	for i, script := range []string{core, recovery, onboarding, history, publish, catalog, navigation, studios} {
		tag, err := tx.Exec(ctx, "INSERT INTO rgs_migrations(version) VALUES($1) ON CONFLICT DO NOTHING", i+1)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 1 {
			if _, err = tx.Exec(ctx, script); err != nil {
				return err
			}
		}
	}
	return tx.Commit(ctx)
}
