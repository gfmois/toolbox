package plugins

import (
	"database/sql"
	"os"
	"path/filepath"
)

type Row struct {
	Name     string
	Path     string
	MTime    int64
	Size     int64
	LastSeen int64
	Version  sql.NullString
	Summary  sql.NullString
}

func NewRow(name string, path string, mTime int64, size int64, lastSeen int64) Row {
	return Row{
		Name:     name,
		Path:     path,
		MTime:    mTime,
		Size:     size,
		LastSeen: lastSeen,
		Version:  sql.NullString{},
		Summary:  sql.NullString{},
	}
}

func NewRowFromFS(path string, lastSeen int64) (Row, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Row{}, err
	}

	return NewRow(
		filepath.Base(path),
		path,
		info.ModTime().Unix(),
		info.Size(),
		lastSeen,
	), nil
}
