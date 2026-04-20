# Toolbox

Toolbox is an extensible Go CLI for running local plugins and storing plugin metadata in SQLite.

The binary exposes two main areas:

- plugin management
- SQLite database utilities

Installed plugins can also be executed directly as top-level `toolbox` commands.

## Features

- simple CLI with local plugin support
- plugin installation from a directory, `.zip`, `.tar.gz`, or `.tgz`
- filesystem-based plugin discovery
- SQLite-backed plugin metadata
- built-in SQLite REPL for quick inspection
- namespace support for grouping plugins
- basic scaffolding for new plugins

## Requirements

- Go 1.25 or newer
- `make` if you want to use the provided `Makefile` targets

## Build

```bash
make build
```

The binary is created at:

```text
bin/toolbox
```

On Windows:

```text
bin/toolbox.exe
```

You can also run it without building:

```bash
go run ./cmd/toolbox
```

## Main Commands

Show help:

```bash
toolbox help
```

Manage plugins:

```bash
toolbox plugin help
```

Manage the database:

```bash
toolbox db help
```

## Global Flags

Toolbox supports two global verbosity flags that can be placed anywhere in the command line. These flags affect command output for all commands except `--help` and `--version` which are always respected.

- `--quiet`: suppresses normal informational output (errors and warnings are still shown).
- `--verbose`: enables additional debug output for internal operations (printed via `PrintDebug`).

Examples:

```bash
toolbox --version
toolbox --verbose plugin list
toolbox --quiet plugin list
```


## Plugins

### Plugin Lifecycle

Create a new plugin scaffold:

```bash
toolbox plugin init ./my-plugin
```

Install a plugin from a local directory:

```bash
toolbox plugin add ./my-plugin
```

Install a compressed plugin:

```bash
toolbox plugin add ./my-plugin.zip
toolbox plugin add ./my-plugin.tar.gz
```

Discover plugins from the plugins directory and sync them into SQLite:

```bash
toolbox plugin discover
```

List plugins stored in SQLite:

```bash
toolbox plugin list
```

Remove an installed plugin:

```bash
toolbox plugin remove my-plugin
```

### How Plugins Are Executed

If a plugin does not define a `namespace`, it runs as a root command:

```bash
toolbox my-plugin
```

If a plugin defines a `namespace`, it runs as a two-level command:

```bash
toolbox dev my-plugin
```

If you run only the namespace, Toolbox prints help for the plugins available in that group:

```bash
toolbox dev
```

### Minimal Plugin Layout

```text
my-plugin/
├── manifest.json
└── bin/
    └── my-plugin
```

### Manifest

Example `manifest.json`:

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

Relevant fields:

- `id`: plugin identifier
- `name`: human-readable name
- `version`: plugin version
- `namespace`: optional group
- `description`: summary shown in help output
- `runtime.type`: `executable` or `command`

For `runtime.type = "executable"`:

- use `runtime.entrypoint`
- the executable must live inside the plugin directory

For `runtime.type = "command"`:

- use `runtime.command`
- on Windows it runs with `powershell.exe -Command`
- on Unix-like systems it runs with `/bin/sh -c`

Example `command` plugin:

```json
{
  "schemaVersion": "1.0",
  "id": "hello",
  "name": "Hello",
  "version": "1.0.0",
  "namespace": "dev",
  "runtime": {
    "type": "command",
    "command": "Write-Output 'hello from toolbox'"
  }
}
```

## Database

Toolbox uses SQLite to store plugin metadata.

Migrate the database:

```bash
toolbox db migrate
```

Open the built-in SQLite REPL:

```bash
toolbox db repl
```

Inside the REPL you can use regular SQL plus these dot commands:

- `.help`
- `.tables`
- `.schema [table]`
- `.indexes [table]`
- `.count [table]`
- `.dump [table]`
- `.exit`

## Paths Used by Toolbox

Toolbox stores its state in:

```text
~/.config/toolbox
```

Important paths:

- installed plugins: `~/.config/toolbox/plugins`
- SQLite database: `~/.config/toolbox/toolbox.db`

On Windows this resolves under the user home directory as well, for example:

```text
C:\Users\<user>\.config\toolbox
```

## Development

Available targets:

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

Run the CLI locally:

```bash
make run ARGS="help"
```

## Notes

- `toolbox plugin discover` scans the plugins directory and syncs metadata into SQLite.
- plugin execution is resolved from the filesystem, not from SQLite
- plugins are validated from their `manifest.json`
