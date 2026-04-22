package sqlite

import (
	"context"
	"database/sql"
)

func migrate(ctx context.Context, db *sql.DB, force bool) error {
	var v int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&v); err != nil {
		return err
	}

	if force {
		v = 0
	}

	if v < 1 {
		if _, err := db.ExecContext(ctx, `
			CREATE TABLE IF NOT EXISTS plugin (
				id TEXT PRIMARY KEY,
				name TEXT NOT NULL,
				path TEXT NOT NULL,
				namespace TEXT,
				mtime INTEGER NOT NULL,
				size INTEGER NOT NULL,
				last_seen INTEGER NOT NULL,
				version TEXT,
				summary TEXT
			);
			PRAGMA user_version = 1;
		`); err != nil {
			return err
		}
		v = 1
	}

	if v < 2 {
		if _, err := db.ExecContext(ctx, `
			CREATE TABLE IF NOT EXISTS settings (
				key   TEXT PRIMARY KEY,
				value TEXT NOT NULL
			);
			PRAGMA user_version = 2;
		`); err != nil {
			return err
		}
	}

	return nil
}
