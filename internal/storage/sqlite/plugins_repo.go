package sqlite

import (
	"context"
	"database/sql"
	"strings"
	"toolbox-cli/internal/plugin"
)

// pluginHasCompositeKey detects whether the `plugin` table uses a composite
// primary key across (namespace, id). Returns false if the table does not
// exist or uses the old single-column primary key on `id`.
func pluginHasCompositeKey(ctx context.Context, db *sql.DB) (bool, error) {
	rows, err := db.QueryContext(ctx, "PRAGMA table_info(plugin)")
	if err != nil {
		return false, err
	}
	defer rows.Close()

	var hasNamespacePK, hasIDPK bool
	for rows.Next() {
		var cid int
		var name string
		var typ string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			return false, err
		}
		if name == "namespace" && pk > 0 {
			hasNamespacePK = true
		}
		if name == "id" && pk > 0 {
			hasIDPK = true
		}
	}

	if err := rows.Err(); err != nil {
		return false, err
	}

	return hasNamespacePK && hasIDPK, nil
}

func UpsertPlugin(ctx context.Context, db *sql.DB, p plugin.Plugin) error {
	record := NewPluginRecord(p)

	composite, err := pluginHasCompositeKey(ctx, db)
	if err != nil {
		return err
	}

	if composite {
		_, err := db.ExecContext(ctx, `
			INSERT INTO plugin(namespace, id, name, path, mtime, size, last_seen, version, summary)
			VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(namespace, id) DO UPDATE SET
				name=excluded.name,
				path=excluded.path,
				mtime=excluded.mtime,
				size=excluded.size,
				last_seen=excluded.last_seen,
				version=COALESCE(excluded.version, plugin.version),
				summary=COALESCE(excluded.summary, plugin.summary)
		`,
			record.Namespace,
			record.ID,
			record.Name,
			record.Path,
			record.MTime,
			record.Size,
			record.LastSeen,
			record.Version,
			record.Summary,
		)
		return err
	}

	// Fallback to legacy schema (id primary key)
	_, err = db.ExecContext(ctx, `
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
	// id may be namespaced as "namespace/id" or just "id"
	key := strings.TrimSpace(id)
	var namespace string
	var pluginID string
	if parts := strings.SplitN(key, "/", 2); len(parts) == 2 {
		namespace = parts[0]
		pluginID = parts[1]
	} else {
		namespace = ""
		pluginID = key
	}

	composite, err := pluginHasCompositeKey(ctx, db)
	if err != nil {
		return err
	}

	if composite {
		_, err := db.ExecContext(ctx, `
			DELETE FROM plugin WHERE namespace = ? AND id = ?
		`, namespace, pluginID)
		return err
	}

	// legacy schema: delete by id only
	_, err = db.ExecContext(ctx, `
		DELETE FROM plugin WHERE id = ?
	`, pluginID)
	return err
}
