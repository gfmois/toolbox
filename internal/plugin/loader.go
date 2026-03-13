package plugin

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const ManifestFileName = "manifest.json"

func LoadManifest(manifestDir string) (Manifest, error) {
	manifestPath := filepath.Join(manifestDir, ManifestFileName)

	file, err := os.Open(manifestPath)
	if err != nil {
		return Manifest{}, fmt.Errorf("open manifest: %q: %w", manifestPath, err)
	}
	defer file.Close()

	var manifest Manifest
	if err := json.NewDecoder(file).Decode(&manifest); err != nil {
		return Manifest{}, fmt.Errorf("decode manifest: %q: %w", manifestPath, err)
	}

	return manifest, nil
}
