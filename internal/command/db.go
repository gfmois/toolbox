package command

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
	"toolbox-cli/internal/app"
	"toolbox-cli/internal/cli"
	"toolbox-cli/internal/config"
	"toolbox-cli/internal/plugin"
	"toolbox-cli/internal/storage/sqlite"
	"toolbox-cli/internal/ui"
)

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer func() { _ = out.Close() }()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}

	return out.Sync()
}

// moveRootPluginsToLocal moves any plugin directories located directly under
// the plugins root into a `local/` namespace subdirectory and updates the
// plugin path in the provided DB. It skips directories named `local` and
// any destinations that already exist.
func moveRootPluginsToLocal(ctx context.Context, pluginsRoot string, db *sqlite.DB) error {
	entries, err := os.ReadDir(pluginsRoot)
	if err != nil {
		return err
	}

	localDir := filepath.Join(pluginsRoot, "local")

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if entry.Name() == "local" {
			continue
		}

		pluginDir := filepath.Join(pluginsRoot, entry.Name())
		manifestPath := filepath.Join(pluginDir, "manifest.json")
		if _, err := os.Stat(manifestPath); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return err
		}

		manifest, err := plugin.LoadManifest(pluginDir)
		if err != nil {
			ui.PrintWarning("failed to load manifest for %s: %v", pluginDir, err)
			continue
		}

		destDir := filepath.Join(localDir, manifest.ID)
		if destDir == pluginDir {
			continue
		}

		if _, err := os.Stat(destDir); err == nil {
			ui.PrintWarning("destination %s already exists; skipping move for %s", destDir, pluginDir)
			continue
		} else if !os.IsNotExist(err) {
			return err
		}

		if err := os.MkdirAll(localDir, 0o755); err != nil {
			return err
		}

		if err := os.Rename(pluginDir, destDir); err != nil {
			return fmt.Errorf("move plugin %s -> %s: %w", pluginDir, destDir, err)
		}

		// Update DB row path for this plugin. After migration namespace should
		// be set to 'local' for previous root plugins. Use that namespace.
		namespace := manifest.Namespace
		if namespace == "" {
			namespace = "local"
		}

		if db != nil && db.SQL != nil {
			if _, err := db.SQL.ExecContext(ctx, `UPDATE plugin SET path = ? WHERE id = ? AND namespace = ?`, destDir, manifest.ID, namespace); err != nil {
				ui.PrintWarning("failed to update DB path for %s: %v", manifest.ID, err)
			}
		}
	}

	return nil
}

func runDB(ctx context.Context, version string, application *app.App, args []string) int {
	if len(args) == 0 {
		cli.PrintDBHelp(version)
		return exitOK
	}

	switch args[0] {
	case cli.CommandHelp:
		cli.PrintDBHelp(version)
		return exitOK
	case cli.CommandDBMigrate:
		if application.DB == nil {
			return failf("sqlite is disabled")
		}

		// Backup DB file before attempting potentially-breaking migration.
		dbPath := config.DBPath()
		ts := time.Now().UTC().Format("20060102T150405")
		backupPath := dbPath + ".bak." + ts

		// Close current DB handle to ensure a consistent filesystem copy.
		if err := application.DB.Close(); err != nil {
			ui.PrintWarning("failed to close DB before backup: %v", err)
		}

		if err := copyFile(dbPath, backupPath); err != nil {
			return failf("failed to backup DB file %s: %v", dbPath, err)
		}
		ui.PrintMessage("Database backup created: %s", backupPath)

		// Re-open DB and attach to application so Migrate() runs on a fresh handle.
		dbNew, err := sqlite.Open(dbPath)
		if err != nil {
			return failf("failed to reopen DB after backup: %v", err)
		}
		application.DB = dbNew

		if err := application.DB.Migrate(ctx); err != nil {
			return fail(err)
		}

		// After successful schema migration, move root plugins into local/<id>
		if err := moveRootPluginsToLocal(ctx, config.PluginsDir(), application.DB); err != nil {
			ui.PrintWarning("plugins moved with warnings: %v", err)
		} else {
			ui.PrintMessage("Moved root plugins into local/ namespace where applicable.")
		}

		ui.PrintMessage("Database migrated!")
		return exitOK
	case cli.CommandDbREPL:
		status, err := runSQLiteTerminal(ctx, application, config.DBPath())
		if err != nil {
			return fail(err)
		}

		return status
	default:
		cli.PrintDBHelp(version)
		return exitError
	}
}
