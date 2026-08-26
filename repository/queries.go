package repository

import (
	"context"
	"database/sql"
)

func CountByStatus(ctx context.Context, db *sql.DB, status string) (int, error) {
	var n int
	e := db.QueryRowContext(ctx, "SELECT count(*) FROM placements WHERE status=?", status).Scan(&n)
	return n, e
}
func Health(ctx context.Context, db *sql.DB) error { return db.PingContext(ctx) }
