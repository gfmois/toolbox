package sqlite

import (
	"context"
	"database/sql"
	"toolbox-cli/internal/plugin"
)

func UpsertPlugin(ctx context.Context, db *sql.DB, p plugin.Plugin) error {
	record := NewPluginRecord(p)

	_, err := db.ExecContext(ctx, `
		INSERT INTO plugin(id, name, path, namespace, mtime, size, last_seen, version, summary)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name=excluded.name,
			path=excluded.path,
			namespace=excluded.namespace,
			mtime=excluded.mtime,
			size=excluded.size,
			last_seen=excluded.last_seen,
			version=COALESCE(excluded.version, plugin.version),
			summary=COALESCE(excluded.summary, plugin.summary)
	`,
		record.ID,
		record.Name,
		record.Path,
		record.Namespace,
		record.MTime,
		record.Size,
		record.LastSeen,
		record.Version,
		record.Summary,
	)

	return err
}

func ListPlugins(ctx context.Context, db *sql.DB) ([]plugin.Plugin, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, name, path, namespace, mtime, size, last_seen, version, summary
		FROM plugin
		ORDER BY namespace, name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []plugin.Plugin
	for rows.Next() {
		var record PluginRecord
		if err := rows.Scan(
			&record.ID,
			&record.Name,
			&record.Path,
			&record.Namespace,
			&record.MTime,
			&record.Size,
			&record.LastSeen,
			&record.Version,
			&record.Summary,
		); err != nil {
			return nil, err
		}

		out = append(out, record.ToPlugin())
	}

	return out, rows.Err()
}

func ListNamespaces(ctx context.Context, db *sql.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT DISTINCT plugin.namespace FROM plugin ORDER BY namespace
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var record PluginRecord
		if err := rows.Scan(&record.Namespace); err != nil {
			return nil, err
		}

		out = append(out, record.Namespace.String)
	}

	return out, rows.Err()
}

func RemovePlugin(ctx context.Context, db *sql.DB, id string) error {
	_, err := db.ExecContext(ctx, `
		DELETE FROM plugin WHERE id = ?
	`, id)
	if err != nil {
		return err
	}

	return nil
}
