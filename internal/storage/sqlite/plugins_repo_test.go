package sqlite

import (
	"context"
	"path/filepath"
	"testing"
	"toolbox-cli/internal/plugin"
)

func TestRemovePluginDeletesRow(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "toolbox.db")
	db, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer func() { _ = db.Close() }()

	ctx := context.Background()
	p := plugin.Plugin{
		ID:       "demo-plugin",
		Name:     "Demo Plugin",
		Path:     filepath.Join(t.TempDir(), "demo-plugin"),
		MTime:    1,
		Size:     1,
		LastSeen: 1,
	}

	if err := UpsertPlugin(ctx, db.SQL, p); err != nil {
		t.Fatalf("UpsertPlugin() error = %v", err)
	}

	if err := RemovePlugin(ctx, db.SQL, p.ID); err != nil {
		t.Fatalf("RemovePlugin() error = %v", err)
	}

	plugins, err := ListPlugins(ctx, db.SQL)
	if err != nil {
		t.Fatalf("ListPlugins() error = %v", err)
	}
	if len(plugins) != 0 {
		t.Fatalf("expected 0 plugins after delete, got %d", len(plugins))
	}
}
