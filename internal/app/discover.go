package app

import (
	"context"
	"time"
	"toolbox-cli/internal/config"
	"toolbox-cli/internal/plugin"
	"toolbox-cli/internal/storage/sqlite"
)

func (a *App) DiscoverPlugins(ctx context.Context) ([]plugin.Plugin, error) {
	plugins, err := plugin.DiscoverPluginsFromFs(plugin.DiscoverOptions{
		RootDir: config.PluginsDir(),
		NowUnix: time.Now().Unix(),
	})
	if err != nil {
		return nil, err
	}

	if a.DB != nil {
		for _, p := range plugins {
			if err := sqlite.UpsertPlugin(ctx, a.DB.SQL, p); err != nil {
				return nil, err
			}
		}
	}

	return plugins, nil
}

func (a *App) ListPlugins(ctx context.Context) ([]plugin.Plugin, error) {
	if a.DB == nil {
		return nil, sqlite.ErrDBDisabled
	}

	return sqlite.ListPlugins(ctx, a.DB.SQL)
}
