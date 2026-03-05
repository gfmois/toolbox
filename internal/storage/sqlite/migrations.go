package sqlite

import (
	"context"
	"database/sql"
)

func migrate(ctx context.Context, db *sql.DB) error {
	var v int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&v); err != nil {
		return err
	}

	if v == 0 {
		if _, err := db.ExecContext(ctx, `
      CREATE TABLE IF NOT EXISTS plugins (
        name TEXT PRIMARY KEY,
        path TEXT NOT NULL,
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

	return nil
}
