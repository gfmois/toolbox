package app

import (
	"context"
	"toolbox-cli/internal/plugin"
	"toolbox-cli/internal/storage/sqlite"
)

type App struct {
	DB *sqlite.DB
}

func NewApp(db *sqlite.DB) *App {
	return &App{DB: db}
}

func (a *App) DiscoverPlugins(ctx context.Context) ([]plugin.Row, error) {
	plugins, err := plugin.DiscoverPluginsFromFs()
	if err != nil {
		return nil, err
	}

	if a.DB != nil {
		for _, plugin := range plugins {
			if err := sqlite.UpsertPlugin(ctx, a.DB.SQL, plugin); err != nil {
				return nil, err
			}
		}
	}

	return plugins, nil
}
