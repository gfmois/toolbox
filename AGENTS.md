# AGENTS.md — toolbox

## Developer commands

| Action | Command |
|---|---|
| Build | `make build` → `bin/toolbox` |
| Run with args | `make run ARGS="plugin list"` |
| Run without building | `go run ./cmd/toolbox help` |
| Test all | `make test` |
| Run single test | `go test ./internal/app -run TestName` |
| Format + vet + tidy | `make fmt && make vet && make tidy` |
| Cross-platform release | `make dist` → `dist/` |
| Clean artifacts | `make clean` |

## Architecture

Single Go binary (module `toolbox-cli`). Entry point: `cmd/toolbox/main.go` → `internal/command.Run()`.

### Internal packages

| Package | What it does |
|---|---|
| `internal/app` | Use cases: add, discover, remove, exec |
| `internal/command` | CLI handlers + `output.go` (exit codes, `fail()`/`failf()`) |
| `internal/fsplugins` | Filesystem: discover, copy, extract, source resolution |
| `internal/plugin` | Domain: manifest, validation, archive, path safety |
| `internal/runtime` | Plugin execution (`executable` / `command` runtimes) |
| `internal/storage/sqlite` | SQLite metadata persistence |
| `internal/ui` | Rendering, theming, prompts, responsive layout |
| `internal/config` | Config loading (version lives here for ldflags) |
| `internal/cli` | CLI constants, help formatting |
| `internal/scaffold` | Plugin scaffold templates |

## Key conventions

- **Version injection**: `VERSION` file → ldflags → `internal/config.version`. Do not hardcode versions.
- **CGO disabled** for release builds: `CGO_ENABLED=0` (uses `modernc.org/sqlite`, a pure-Go driver).
- **Plugin execution resolves from filesystem**, not SQLite. `toolbox plugin discover` syncs filesystem → SQLite metadata.
- **Reserved namespaces**: `help`, `plugin` — do not allow plugins to use these.
- **DB path**: `~/.config/toolbox/toolbox.db`. Plugins root: `~/.config/toolbox/plugins`.
- **Breaking migration** (`toolbox db migrate`) is NOT run on startup. Must be invoked explicitly.

## CI / release

- `develop` push → auto-bump patch in `VERSION` (skip with `[skip ci]`).
- `main` push → build + release to Forgejo + mirror to GitHub (requires `GH_RELEASE_TOKEN` and `GH_RELEASE_REPOSITORY` secrets).

## Runtime type rules

- `runtime.type` = `executable`: runs `bin/<entrypoint>` from plugin dir
- `runtime.type` = `command`: runs via `/bin/sh -c` (Unix) or `powershell.exe -Command` (Windows)
- Entrypoint path must stay inside plugin directory (path traversal rejected).
