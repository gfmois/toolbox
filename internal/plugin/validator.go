package plugin

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

var pluginIDPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-_]*$`)

func ValidateManifest(pluginDir string, m Manifest) error {
	if strings.TrimSpace(m.SchemaVersion) == "" {
		return fmt.Errorf("manifest: schemaVersion is required")
	}

	if strings.TrimSpace(m.ID) == "" {
		return fmt.Errorf("manifest: ID is required")
	}

	if !pluginIDPattern.MatchString(m.ID) {
		return fmt.Errorf("manifest: invalid id %q", m.ID)
	}

	if strings.TrimSpace(m.Name) == "" {
		return fmt.Errorf("manifest: name is required")
	}

	if strings.TrimSpace(m.Version) == "" {
		return fmt.Errorf("manifest: version is required")
	}

	switch m.Runtime.Type {
	case "executable":
		if strings.TrimSpace(m.Runtime.Entrypoint) == "" {
			return fmt.Errorf("manifest: runtime.entrypoint is required for executable runtime")
		}
		if err := validateRelativePathInsidePlugin(pluginDir, m.Runtime.Entrypoint); err != nil {
			return fmt.Errorf("manifest: invalid runtime.entrypoint: %w", err)
		}

	case "command":
		if strings.TrimSpace(m.Runtime.Command) == "" {
			return fmt.Errorf("manifest: runtime.command is required for command runtime")
		}
	default:
		return fmt.Errorf("manifest: unsupported runtime.type %q", m.Runtime.Type)
	}

	seen := make(map[string]struct{}, len(m.Commands))
	for _, cmd := range m.Commands {
		name := strings.TrimSpace(cmd.Name)
		if name == "" {
			return fmt.Errorf("manifest: command name is required")
		}

		if _, exists := seen[name]; exists {
			return fmt.Errorf("manifest: duplicate command %q", name)
		}

		seen[name] = struct{}{}
	}

	return nil
}

func validateRelativePathInsidePlugin(pluginDir string, rel string) error {
	if filepath.IsAbs(rel) {
		return fmt.Errorf("absolute paths are not allowed")
	}

	cleanRoot := filepath.Clean(pluginDir)
	resolved := filepath.Clean(filepath.Join(cleanRoot, rel))

	relative, err := filepath.Rel(cleanRoot, resolved)
	if err != nil {
		return err
	}

	if relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return fmt.Errorf("path escapes plugin directory")
	}

	return nil
}
