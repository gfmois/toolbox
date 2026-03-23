package command

import (
	"os"
	"path/filepath"
	"toolbox-cli/internal/config"
	"toolbox-cli/internal/storage/sqlite"
	"toolbox-cli/internal/ui"
)

func openDB() *sqlite.DB {
	path := config.DBPath()
	if err := ensureDBFile(path); err != nil {
		ui.PrintWarning("sqlite disabled: %v", err)
		return nil
	}

	db, err := sqlite.Open(path)
	if err != nil {
		ui.PrintWarning("sqlite disabled: %v", err)
		return nil
	}

	return db
}

func ensureDBFile(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}

	return file.Close()
}
