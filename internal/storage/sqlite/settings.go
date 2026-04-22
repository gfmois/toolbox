package sqlite

import (
	"context"
	"database/sql"
	"errors"
)

// SettingKeyUIPalette is the settings key for the active UI palette name.
const SettingKeyUIPalette = "ui.palette"

// GetSetting retrieves a setting value by key. Returns (value, true, nil) when
// found, ("", false, nil) when the key does not exist, or ("", false, err) on
// a database error.
func GetSetting(ctx context.Context, db *sql.DB, key string) (string, bool, error) {
	var value string
	err := db.QueryRowContext(ctx, "SELECT value FROM settings WHERE key = ?", key).Scan(&value)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", false, nil
		}
		return "", false, err
	}
	return value, true, nil
}

// SetSetting inserts or updates a setting value.
func SetSetting(ctx context.Context, db *sql.DB, key, value string) error {
	_, err := db.ExecContext(ctx,
		`INSERT INTO settings (key, value) VALUES (?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
		key, value)
	return err
}
