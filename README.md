# Toolbox

Toolbox is an extensible Go CLI for installing and running local plugins.  
It combines:

- **plugin management** (`toolbox plugin ...`)
- **SQLite tooling** for metadata inspection (`toolbox db ...`)

Installed plugins can be executed as native `toolbox` commands.

## What you get

- Plugin install from:
  - local folder
  - local archive (`.zip`, `.tar.gz`, `.tgz`)
  - remote archive URL (`http(s)://...zip|tar.gz|tgz`)
- Filesystem-based plugin discovery and execution
- SQLite-backed plugin metadata storage
- Built-in SQLite REPL with dot commands (`.tables`, `.schema`, `.dump`, ...)
- Namespaced plugin commands (for grouped command trees)
- Interactive plugin scaffold command (`toolbox plugin init`)

## Requirements

- Go **1.25+**
- `make` (optional, but recommended for common tasks)

---

## Quick start

Build and run:

```bash
make build
./bin/toolbox help
```

Without building:

```bash
go run ./cmd/toolbox help
```

On Windows, the binary path is:

```text
bin/toolbox.exe
```

## Command quick reference

```bash
toolbox help
toolbox plugin help
toolbox db help
toolbox --version
```

### Global flags

Global flags can be placed anywhere in the command line:

- `--quiet` suppresses normal informational output
- `--verbose` enables debug output

Examples:

```bash
toolbox --verbose plugin discover
toolbox plugin list --quiet
toolbox --version
```

---

## Plugin workflow

### 1. Scaffold a plugin

```bash
toolbox plugin init ./my-plugin
```

`plugin init` is interactive and asks for:

- namespace (default: `dev`)
- id
- name
- description

### 2. Install a plugin

From folder:

```bash
toolbox plugin add ./my-plugin
```

From archive:

```bash
toolbox plugin add ./my-plugin.zip
toolbox plugin add ./my-plugin.tar.gz
```

From URL:

```bash
toolbox plugin add https://example.com/my-plugin.tar.gz
```

When installing from URL, Toolbox previews manifest fields and asks for confirmation before install.

### 3. Discover and list plugins

Sync plugins from filesystem into SQLite metadata:

```bash
toolbox plugin discover
```

List plugins from SQLite:

```bash
toolbox plugin list
```

### 4. Run and remove plugins

Remove plugin:

```bash
toolbox plugin remove my-plugin
```

Run root plugin:

```bash
toolbox my-plugin
```

Run namespaced plugin:

```bash
toolbox dev my-plugin
```

Run only namespace to get namespace-level help:

```bash
toolbox dev
```

---

## Plugin authoring

### Minimal layout (`runtime.type = "executable"`)

```text
my-plugin/
├── manifest.json
└── bin/
    └── my-plugin
```

### Manifest example (`executable`)

```json
{
  "schemaVersion": "1.0",
  "id": "example-plugin",
  "name": "Example Plugin",
  "version": "0.1.0",
  "description": "Describe what your plugin does",
  "namespace": "",
  "runtime": {
    "type": "executable",
    "entrypoint": "bin/example-plugin"
  }
}
```

### Manifest example (`command`)

```json
{
  "schemaVersion": "1.0",
  "id": "hello",
  "name": "Hello",
  "version": "1.0.0",
  "namespace": "dev",
  "runtime": {
    "type": "command",
    "command": "echo hello from toolbox"
  }
}
```

### Manifest rules (enforced)

- Required: `schemaVersion`, `id`, `name`, `version`, `runtime.type`
- `runtime.type` must be `executable` or `command`
- For `executable`, `runtime.entrypoint` is required
- For `command`, `runtime.command` is required
- `id` and `namespace` pattern: `^[a-z0-9][a-z0-9-_]*$`
- Reserved namespaces: `help`, `plugin`
- `runtime.entrypoint` must stay inside plugin directory (path escape is rejected)

### Runtime behavior

- `runtime.type = "executable"`: executes the plugin binary directly
- `runtime.type = "command"`:
  - Unix-like: `/bin/sh -c`
  - Windows: `powershell.exe -NoProfile -NonInteractive -Command`

Both runtime-defined args and user-provided CLI args are forwarded to execution.

---

## Database and REPL

Toolbox stores plugin metadata in SQLite at:

```text
~/.config/toolbox/toolbox.db
```

The DB is opened and migrated automatically when Toolbox starts.

Force migration manually:

```bash
toolbox db migrate
```

Open SQLite REPL:

```bash
toolbox db repl
```

Supported REPL dot commands:

- `.help`
- `.tables`
- `.schema [table]`
- `.indexes [table]`
- `.count [table]`
- `.dump [table]`
- `.exit` / `.quit`

---

## Storage paths

Toolbox base directory:

```text
~/.config/toolbox
```

Important paths:

- Plugins root: `~/.config/toolbox/plugins`
- SQLite DB: `~/.config/toolbox/toolbox.db`

Windows example:

```text
C:\Users\<user>\.config\toolbox
```

---

## Development

### Common targets

```bash
make tidy
make fmt
make vet
make test
make build
make run
make clean
make dist
```

Run locally with args:

```bash
make run ARGS="plugin list"
```

Run one test:

```bash
go test ./internal/app -run TestResolvePluginTargetParsesExplicitNamespaceAndPlugin
```

### Build artifacts

- Local binary: `bin/toolbox` (or `bin/toolbox.exe`)
- Cross-platform release binaries: `dist/`
- Build version comes from `VERSION` and is injected via linker flags

---

## Operational notes

- Plugin execution resolves from the **filesystem**, not from SQLite.
- `toolbox plugin discover` is the sync point from filesystem -> SQLite metadata.
- If `plugin add` is run with a source path for an already-installed plugin, Toolbox can optionally remove the source path after prompting.
