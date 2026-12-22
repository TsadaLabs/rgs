package platform

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"time"
)

// One refresh loop per sandbox admin service. Reads keep the previous snapshot.
func Aggregate(ctx context.Context, db *pgxpool.Pool) {
	for ctx.Err() == nil {
		if _, err := db.Exec(ctx, "REFRESH MATERIALIZED VIEW CONCURRENTLY daily"); err != nil && ctx.Err() == nil {
			log.Print("daily summary refresh failed")
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(2 * time.Second):
		}
	}
}
