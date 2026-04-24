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

	if v < 3 {
		// Do not auto-migrate to schema 3 during normal Open(). Only perform
		// the breaking schema migration when explicitly requested via the CLI
		// `toolbox db migrate` which sets force=true.
		if !force {
			return nil
		}

		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}

		// Create new table with composite PRIMARY KEY (namespace, id)
		if _, err := tx.ExecContext(ctx, `
			CREATE TABLE IF NOT EXISTS plugin_new (
				namespace TEXT NOT NULL DEFAULT '',
				id TEXT NOT NULL,
				name TEXT NOT NULL,
				path TEXT NOT NULL,
				mtime INTEGER NOT NULL,
				size INTEGER NOT NULL,
				last_seen INTEGER NOT NULL,
				version TEXT,
				summary TEXT,
				PRIMARY KEY (namespace, id)
			);
		`); err != nil {
			_ = tx.Rollback()
			return err
		}

		// If old plugin table exists, migrate data into the new table
		var exists int
		if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name='plugin'").Scan(&exists); err != nil {
			_ = tx.Rollback()
			return err
		}
		if exists > 0 {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO plugin_new(namespace, id, name, path, mtime, size, last_seen, version, summary)
				SELECT COALESCE(NULLIF(namespace, ''), 'local'), id, name, path, mtime, size, last_seen, version, summary FROM plugin;
			`); err != nil {
				_ = tx.Rollback()
				return err
			}
			if _, err := tx.ExecContext(ctx, `DROP TABLE plugin;`); err != nil {
				_ = tx.Rollback()
				return err
			}
		}

		if _, err := tx.ExecContext(ctx, `ALTER TABLE plugin_new RENAME TO plugin;`); err != nil {
			_ = tx.Rollback()
			return err
		}

		if _, err := tx.ExecContext(ctx, `PRAGMA user_version = 3;`); err != nil {
			_ = tx.Rollback()
			return err
		}

		if err := tx.Commit(); err != nil {
			return err
		}

		v = 3
	}

	return nil
}
