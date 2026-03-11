package plugin

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

var namePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-_]*$`)

var reservedNamespaces = map[string]struct{}{
	"help":   {},
	"plugin": {},
}

func ValidateManifest(pluginDir string, m Manifest) error {
	if strings.TrimSpace(m.SchemaVersion) == "" {
		return fmt.Errorf("manifest: schemaVersion is required")
	}

	if strings.TrimSpace(m.ID) == "" {
		return fmt.Errorf("manifest: id is required")
	}

	if !namePattern.MatchString(m.ID) {
		return fmt.Errorf("manifest: invalid id %q", m.ID)
	}

	if strings.TrimSpace(m.Name) == "" {
		return fmt.Errorf("manifest: name is required")
	}

	if strings.TrimSpace(m.Version) == "" {
		return fmt.Errorf("manifest: version is required")
	}

	if m.Namespace != "" {
		if !namePattern.MatchString(m.Namespace) {
			return fmt.Errorf("manifest: invalid namespace %q", m.Namespace)
		}
		if _, exists := reservedNamespaces[m.Namespace]; exists {
			return fmt.Errorf("manifest: namespace %q is reserved", m.Namespace)
		}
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
