package app

import (
	"toolbox-cli/internal/storage/sqlite"
)

type App struct {
	DB *sqlite.DB
}

func NewApp(db *sqlite.DB) *App {
	return &App{DB: db}
}
