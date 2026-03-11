package plugin

import (
	"os"
	"path/filepath"
)

type Plugin struct {
	ID        string
	Name      string
	Path      string
	Namespace string
	MTime     int64
	Size      int64
	LastSeen  int64
	Version   *string
	Summary   *string
	Manifest  Manifest
}

func NewPluginFromFS(path string, manifest Manifest, lastSeen int64) (Plugin, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Plugin{}, err
	}

	var version *string
	if manifest.Version != "" {
		v := manifest.Version
		version = &v
	}

	var summary *string
	if manifest.Description != "" {
		s := manifest.Description
		summary = &s
	}

	return Plugin{
		ID:        manifest.ID,
		Name:      manifest.Name,
		Path:      filepath.Clean(path),
		Namespace: manifest.Namespace,
		MTime:     info.ModTime().Unix(),
		Size:      info.Size(),
		LastSeen:  lastSeen,
		Version:   version,
		Summary:   summary,
		Manifest:  manifest,
	}, nil
}

func (p Plugin) FullCommand() string {
	if p.Namespace == "" {
		return p.ID
	}
	return p.Namespace + " " + p.ID
}
