package storage

import (
	"context"
	"database/sql"
)

var migrations = []string{
	`CREATE TABLE IF NOT EXISTS schema_migrations(version INTEGER PRIMARY KEY, applied_at TEXT NOT NULL);`,
	`CREATE TABLE IF NOT EXISTS users(id INTEGER PRIMARY KEY, username TEXT UNIQUE NOT NULL, display_name TEXT NOT NULL, role TEXT NOT NULL, password_hash TEXT NOT NULL, active INTEGER NOT NULL DEFAULT 1, created_at TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS sessions(id TEXT PRIMARY KEY, user_id INTEGER NOT NULL REFERENCES users(id), expires_at TEXT NOT NULL, revoked_at TEXT);
CREATE TABLE IF NOT EXISTS companies(id INTEGER PRIMARY KEY, name TEXT NOT NULL, city TEXT NOT NULL, active INTEGER NOT NULL DEFAULT 1, created_at TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS positions(id INTEGER PRIMARY KEY, company_id INTEGER NOT NULL REFERENCES companies(id), title TEXT NOT NULL, capacity INTEGER NOT NULL, filled INTEGER NOT NULL DEFAULT 0, version INTEGER NOT NULL DEFAULT 1, active INTEGER NOT NULL DEFAULT 1, UNIQUE(company_id,title));
CREATE TABLE IF NOT EXISTS students(id INTEGER PRIMARY KEY, user_id INTEGER NOT NULL UNIQUE REFERENCES users(id), name TEXT NOT NULL, major TEXT NOT NULL, credits INTEGER NOT NULL DEFAULT 0, eligible INTEGER NOT NULL DEFAULT 1);
CREATE TABLE IF NOT EXISTS placements(id INTEGER PRIMARY KEY, student_id INTEGER NOT NULL REFERENCES students(id), position_id INTEGER NOT NULL REFERENCES positions(id), status TEXT NOT NULL, start_date TEXT NOT NULL, end_date TEXT, version INTEGER NOT NULL DEFAULT 1, agreement_ref TEXT UNIQUE NOT NULL);
CREATE TABLE IF NOT EXISTS trainings(id INTEGER PRIMARY KEY, placement_id INTEGER NOT NULL REFERENCES placements(id), title TEXT NOT NULL, passed INTEGER NOT NULL DEFAULT 0, completed_at TEXT);
CREATE TABLE IF NOT EXISTS attendances(id INTEGER PRIMARY KEY, placement_id INTEGER NOT NULL REFERENCES placements(id), work_date TEXT NOT NULL, location TEXT NOT NULL, minutes INTEGER NOT NULL, verified INTEGER NOT NULL DEFAULT 0, UNIQUE(placement_id,work_date));
CREATE TABLE IF NOT EXISTS evidence(id INTEGER PRIMARY KEY, placement_id INTEGER NOT NULL REFERENCES placements(id), kind TEXT NOT NULL, summary TEXT NOT NULL, status TEXT NOT NULL, submitted_by INTEGER NOT NULL REFERENCES users(id), reviewed_by INTEGER REFERENCES users(id), submitted_at TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS safety_events(id INTEGER PRIMARY KEY, placement_id INTEGER NOT NULL REFERENCES placements(id), severity TEXT NOT NULL, description TEXT NOT NULL, reported_at TEXT NOT NULL, resolved_at TEXT, confidential INTEGER NOT NULL DEFAULT 1);
CREATE TABLE IF NOT EXISTS audit_events(id INTEGER PRIMARY KEY, actor_id INTEGER REFERENCES users(id), action TEXT NOT NULL, entity TEXT NOT NULL, entity_id INTEGER NOT NULL, result TEXT NOT NULL, request_id TEXT NOT NULL, created_at TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS jobs(id INTEGER PRIMARY KEY, kind TEXT NOT NULL, payload TEXT NOT NULL, attempts INTEGER NOT NULL DEFAULT 0, available_at TEXT NOT NULL, completed_at TEXT, last_error TEXT NOT NULL DEFAULT '');
CREATE INDEX IF NOT EXISTS idx_placements_student ON placements(student_id,status); CREATE INDEX IF NOT EXISTS idx_evidence_placement ON evidence(placement_id,status); CREATE INDEX IF NOT EXISTS idx_jobs_available ON jobs(available_at,completed_at);`,
	`ALTER TABLE students ADD COLUMN emergency_contact TEXT NOT NULL DEFAULT '';`,
}

func Migrate(ctx context.Context, db *DB) error {
	for i, m := range migrations {
		var exists int
		err := db.SQL.QueryRowContext(ctx, "SELECT count(*) FROM schema_migrations WHERE version=?", i+1).Scan(&exists)
		if err != nil && i > 0 {
			return err
		}
		if exists > 0 {
			continue
		}
		if err := db.Tx(ctx, func(tx *sql.Tx) error {
			if _, e := tx.ExecContext(ctx, m); e != nil {
				return e
			}
			_, e := tx.ExecContext(ctx, "INSERT INTO schema_migrations(version,applied_at) VALUES(?,datetime('now'))", i+1)
			return e
		}); err != nil {
			return err
		}
	}
	return nil
}
