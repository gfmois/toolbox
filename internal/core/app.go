package core

import (
	"context"
	"toolbox-cli/internal/plugins"
	"toolbox-cli/internal/storage/sqlite"
)

type App struct {
	DB *sqlite.DB
}

func NewApp(db *sqlite.DB) *App {
	return &App{
		DB: db,
	}
}

func (app *App) DiscoverPlugins(ctx context.Context) ([]plugins.Row, error) {
	plugins, err := DiscoverPluginsFromFs()
	if err != nil {
		return nil, err
	}

	if app.DB != nil {
		for _, plugin := range plugins {
			if err := sqlite.UpsertPlugin(ctx, app.DB.SQL, plugin); err != nil {
				return nil, err
			}
		}
	}

	return plugins, nil
}
