package plugin

type Manifest struct {
	SchemaVersion string  `json:"schemaVersion"`
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Version       string  `json:"version"`
	Namespace     string  `json:"namespace,omitempty"`
	Description   string  `json:"description,omitempty"`
	Author        string  `json:"author,omitempty"`
	License       string  `json:"license,omitempty"`
	Runtime       Runtime `json:"runtime"`
}

type Runtime struct {
	Type       string   `json:"type"` // executable | command
	Entrypoint string   `json:"entrypoint,omitempty"`
	Command    string   `json:"command,omitempty"`
	Args       []string `json:"args,omitempty"`
}
