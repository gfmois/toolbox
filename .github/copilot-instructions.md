# Copilot Instructions for `toolbox-cli`

## Build, test, and lint

- **Requirements:** Go **1.25+**.
- **Primary workflow uses `Makefile`:**
  - `make build` — build `bin/toolbox` (or `bin/toolbox.exe` on Windows)
  - `make test` — run all tests (`go test ./...`)
  - `make vet` — run static checks (`go vet ./...`)
  - `make fmt` — format code (`go fmt ./...`)
  - `make tidy` — tidy module dependencies
  - `make run ARGS="help"` — run CLI locally with arguments
- **Run a single test:** `go test ./internal/app -run TestResolvePluginTargetParsesExplicitNamespaceAndPlugin`
- **Run a single package test file target (example):** `go test ./internal/plugin -run TestBuildExecCommandForCommandRuntimeUsesShell`

## High-level architecture

- Entry point is `cmd/toolbox/main.go`, which delegates to `internal/command.Run`.
- `internal/command` is the CLI routing layer:
  - Parses global verbosity flags (`--quiet`, `--verbose`) from any position.
  - Opens SQLite via `openDB()` (best-effort), builds `app.NewApp(db)`, then routes to:
    - `runDB` (`toolbox db ...`)
    - `runPlugins` (`toolbox plugin ...`)
    - `runPluginExec` (unknown top-level command → plugin execution path)
  - `--help`/`--version` are handled before command dispatch.
- `internal/app` is the orchestration layer over plugin filesystem + optional SQLite:
  - `AddPlugin`, `RemovePlugin`, `DiscoverPlugins`, `ListPlugins`, `ExecPlugin`, `InitPlugin`.
  - `AddPlugin` flow: resolve source (dir/archive) → load+validate manifest → copy to `${PluginsDir()}/${manifest.id}` → rebuild plugin model from installed files → upsert SQLite metadata (if DB enabled).
  - `DiscoverPlugins` flow: scan plugin dirs from filesystem → validate each manifest → upsert metadata to SQLite.
  - `ExecPlugin` resolves runnable plugins from filesystem discovery, not from SQLite.
- `internal/plugin` contains domain logic:
  - Manifest loading/validation (`manifest.json` contract, runtime rules, namespace restrictions).
  - Discovery from plugins directory with duplicate command detection (`namespace/id` uniqueness).
  - Archive extraction (`.zip`, `.tar.gz`, `.tgz`) with path traversal protection.
  - Runtime execution for `executable` and `command` plugin types:
    - `executable`: direct process invocation
    - `command`: shell invocation (`/bin/sh -c` or `powershell.exe -Command`)
- `internal/storage/sqlite` is metadata persistence:
  - `Open` uses SQLite DSN pragmas (WAL, busy timeout, foreign keys), pings DB, then runs migrations automatically.
  - Stores plugin metadata in `plugin` table; SQLite is optional at runtime (CLI degrades if DB cannot open).
- `internal/config` centralizes filesystem locations:
  - `~/.config/toolbox/plugins` for installed plugins
  - `~/.config/toolbox/toolbox.db` for SQLite DB
  - Version is build-injected but falls back to `VERSION` file when available.

## Key repository conventions

- **Filesystem is source of truth for execution.** SQLite is for metadata/listing; plugin execution/discovery is filesystem-driven.
- **Plugin manifest rules are strict:** `schemaVersion`, `id`, `name`, `version`, and runtime-specific fields are required; IDs/namespaces must match `^[a-z0-9][a-z0-9-_]*$`; `plugin` and `help` namespaces are reserved.
- **Security-sensitive path handling is explicit:** plugin entrypoints must remain inside plugin directory; archive extraction rejects escaping paths.
- **Plugin install path convention:** installed plugin directory is always `${config.PluginsDir()}/${manifest.id}`.
- **Runtime behavior depends on type:**
  - `executable` runs the entrypoint directly.
  - `command` runs through shell (`/bin/sh -c` on Unix, `powershell.exe -Command` on Windows).
- **Output/UX convention:** use `internal/ui` helpers (`PrintError`, `PrintWarning`, `PrintMessage`, table/list helpers) and respect global verbosity.
- **Namespace command UX:** a single token matching a namespace (e.g. `toolbox dev`) shows namespace help instead of executing a plugin.
- **Versioning/release convention:** `VERSION` is authoritative for release versioning; `make build` injects it into `internal/config.version`, Forgejo workflows bump patch on `develop`, and `main` publishes binary artifacts to both Forgejo releases and a GitHub mirror repository.
- **Path-sensitive tests convention:** tests touching config paths set `HOME`/`USERPROFILE` to temp dirs instead of writing to real user config paths.

## MCP server setup in this repo

- Workspace MCP config is committed at **`.vscode/mcp.json`**.
- The configured default server is **GitHub MCP (remote)** via `https://api.githubcopilot.com/mcp/`.
- In supported IDEs, authenticate the `github` server when prompted (OAuth/PAT flow handled by the IDE).
