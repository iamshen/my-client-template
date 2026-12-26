# Native Client Starter — Reference

Detailed reference for `native-client-starter`. Keep `SKILL.md` concise; load this file when deriving parameters, enabling optional modules, or troubleshooting.

## 1. Automatic Identifier Derivation

When the user only provides a display name (e.g. `"Pulse Note"`), `scripts/create_app.go` derives valid defaults matching `scripts/bootstrap.go`:

| Flag | Rule | Example (`"Pulse Note"`) |
| :--- | :--- | :--- |
| `--name` | User-supplied display name (`letters/digits/space/./-`) | `Pulse Note` |
| `--slug` | Lowercase ASCII words joined by `-` | `pulse-note` |
| `--module` | `example.com/<slug>` (override with real repo path when known) | `example.com/pulse-note` |
| `--bundle` | `com.example.<alphanumeric-slug>` (avoids Kotlin reserved keywords) | `com.example.pulsenote` |
| `--prefix` | Uppercase ASCII words joined by `_` with trailing `_` | `PULSE_NOTE_` |

If the display name is non-ASCII (e.g. `"星尘笔记"`), ask the user for an English `--slug` (e.g. `stardust-notes`) or provide `--slug`, `--module`, `--bundle`, and `--prefix` explicitly.

## 2. Template Root Resolution Order

`scripts/create_app.go` resolves the template repository root in this order (works even when invoked through a Windows NTFS Junction or POSIX symlink):

1. Explicit `--template <dir>` flag.
2. Environment variable `MYCLIENT_TEMPLATE_DIR`.
3. Symlink-resolved path of `create_app.go` (`filepath.EvalSymlinks` → walk up 3 levels from `skill/native-client-starter/scripts/create_app.go`).

Paths excluded when copying into `--dest`:
- `.git`
- `skill`
- `.bootstrap.json`
- `scripts/install-skill.ps1`, `scripts/install-skill.sh`, `scripts/install_skill.go`
- Build artifacts (`dist`, `build`, `.gradle`, `DerivedData`)

## 3. Optional Native Capabilities

Enable only when the product actually needs them (details in the new repo's `docs/ARCHITECTURE.md`):

- **Embedded native terminal (`libghostty-vt`)**: Isolate `github.com/egoist/mygo/plugins/terminal` in a desktop-only build-tagged adapter; stay `CGO_ENABLED=0` via purego.
- **Embedded SQLite**: Use pure-Go `github.com/ncruces/go-sqlite3` with forward-only `PRAGMA user_version` transactional migrations.
- **Browser companion (`GOOS=js GOARCH=wasm`)**: Add `cmd/<slug>-web` behind `js && wasm` build tags sharing portable state/UI logic — never add React/Electron.
- **iOS Live Activity / Dynamic Island**: Extend `mobile/ios/Shared/AppLiveActivityAttributes.swift` and add a WidgetKit extension target in Xcode.
- **Remote & Mobile Sync**: Wire `cmd/<slug>-serve` with versioned snapshots + WebSocket/SSE revision streams following `docs/STATE_INVARIANTS.md`.

## 4. Verification & Troubleshooting

- **Offline Go checks:** Run with `CGO_ENABLED=0` and `GOPROXY=off` (requires warm local module cache with `github.com/egoist/mygo` and the template's seeded `go.sum`).
- **Windows default Go older than `go.mod`:** Go's `GOTOOLCHAIN=auto` automatically switches to the version in `go.mod` once inside the project directory.
- **Review screenshots:** Set `<PREFIX>SCREENSHOT_DIR` to a temp folder outside the repository (e.g. `$env:TEMP\app-shots`), then run `go test -v ./internal/ui`.
- **Updating the installed skill across all agents:** Re-run `scripts/install-skill.ps1` (Windows) or `scripts/install-skill.sh` (macOS/Linux) from the template repo root. Because installations use directory junctions/symlinks, edits to `skill/native-client-starter/` take effect immediately for every linked agent.
