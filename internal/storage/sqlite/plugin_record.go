package sqlite

import (
	"database/sql"
	"toolbox-cli/internal/plugin"
)

type PluginRecord struct {
	ID        string
	Name      string
	Path      string
	Namespace sql.NullString
	MTime     int64
	Size      int64
	LastSeen  int64
	Version   sql.NullString
	Summary   sql.NullString
}

func NewPluginRecord(p plugin.Plugin) PluginRecord {
	// always store namespace as a valid string (empty string for root plugins)
	namespace := sql.NullString{
		String: p.Namespace,
		Valid:  true,
	}

	var version sql.NullString
	if p.Version != nil {
		version = sql.NullString{
			String: *p.Version,
			Valid:  true,
		}
	}

	var summary sql.NullString
	if p.Summary != nil {
		summary = sql.NullString{
			String: *p.Summary,
			Valid:  true,
		}
	}

	return PluginRecord{
		ID:        p.ID,
		Name:      p.Name,
		Path:      p.Path,
		Namespace: namespace,
		MTime:     p.MTime,
		Size:      p.Size,
		LastSeen:  p.LastSeen,
		Version:   version,
		Summary:   summary,
	}
}

func (r PluginRecord) ToPlugin() plugin.Plugin {
	var namespace string
	if r.Namespace.Valid {
		namespace = r.Namespace.String
	}

	var version *string
	if r.Version.Valid {
		v := r.Version.String
		version = &v
	}

	var summary *string
	if r.Summary.Valid {
		s := r.Summary.String
		summary = &s
	}

	return plugin.Plugin{
		ID:        r.ID,
		Name:      r.Name,
		Path:      r.Path,
		Namespace: namespace,
		MTime:     r.MTime,
		Size:      r.Size,
		LastSeen:  r.LastSeen,
		Version:   version,
		Summary:   summary,
	}
}
