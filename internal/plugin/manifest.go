package plugin

type Manifest struct {
	SchemaVersion string    `json:"schemaVersion"`
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Version       string    `json:"version"`
	Description   string    `json:"description,omitempty"`
	Author        string    `json:"author,omitempty"`
	Runtime       Runtime   `json:"runtime"`
	Commands      []Command `json:"commands,omitempty"`
}

type Runtime struct {
	Type       string   `json:"type"` // executable | command
	Entrypoint string   `json:"entrypoint,omitempty"`
	Command    string   `json:"command,omitempty"`
	Args       []string `json:"args,omitempty"`
}

type Command struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Usage       string `json:"usage,omitempty"`
}
