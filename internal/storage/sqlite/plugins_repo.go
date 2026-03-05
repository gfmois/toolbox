package sqlite

import (
	"context"
	"database/sql"
	"time"
	"toolbox-cli/internal/plugins"
)

func UpsertPlugin(ctx context.Context, db *sql.DB, p plugins.Row) error {
	_, err := db.ExecContext(ctx, `
    INSERT INTO plugins(name, path, mtime, size, last_seen, version, summary)
    VALUES(?, ?, ?, ?, ?, ?, ?)
    ON CONFLICT(name) DO UPDATE SET
      path=excluded.path,
      mtime=excluded.mtime,
      size=excluded.size,
      last_seen=excluded.last_seen,
      version=COALESCE(excluded.version, plugins.version),
      summary=COALESCE(excluded.summary, plugins.summary)
  `, p.Name, p.Path, p.MTime, p.Size, p.LastSeen, p.Version, p.Summary)
	return err
}

func ListPlugins(ctx context.Context, db *sql.DB) ([]plugins.Row, error) {
	rows, err := db.QueryContext(ctx, `SELECT name, path, mtime, size, last_seen, version, summary FROM plugins ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []plugins.Row
	for rows.Next() {
		var r plugins.Row
		if err := rows.Scan(&r.Name, &r.Path, &r.MTime, &r.Size, &r.LastSeen, &r.Version, &r.Summary); err != nil {
			return nil, err
		}
		out = append(out, r)
	}

	return out, rows.Err()
}

func NowUnix() int64 { return time.Now().Unix() }
