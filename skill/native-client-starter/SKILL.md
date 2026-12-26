---
name: native-client-starter
description: Scaffold and develop 100% native multi-platform client apps (pure Go + MyGo GPU desktop with CGO_ENABLED=0, headless Go daemon, SwiftUI iOS with Live Activity, Kotlin Jetpack Compose Android, zero Electron/WebView/Node). Use when the user wants to create a new native client app from their template, start a MyGo desktop/mobile app, or mentions "原生客户端模板", "新建客户端", "MyGo 客户端", or "native-client-starter".
---

# Native Client Starter

Bootstrap a clean, zero-Electron, zero-WebView, `CGO_ENABLED=0` multi-platform client project from the local template repository and enforce its architecture, design system, and regression fences from day one.

## Quick start

Preview first (`-DryRun` / `--dry-run`), then create the project:

```powershell
# Windows (PowerShell)
& "<skill-dir>\scripts\create-app.ps1" -Dest "C:\code\pulse-note" -Name "Pulse Note" -DryRun
& "<skill-dir>\scripts\create-app.ps1" -Dest "C:\code\pulse-note" -Name "Pulse Note" -Verify -GitInit
```

```bash
# macOS / Linux (Bash)
bash "<skill-dir>/scripts/create-app.sh" --dest "$HOME/code/pulse-note" --name "Pulse Note" --dry-run
bash "<skill-dir>/scripts/create-app.sh" --dest "$HOME/code/pulse-note" --name "Pulse Note" --verify --git-init
```

Optional overrides: `-Slug` / `--slug`, `-Module` / `--module`, `-Bundle` / `--bundle`, `-Prefix` / `--prefix`, `-Template` / `--template`. When omitted, `slug`, `module`, `bundle`, and `prefix` are derived automatically from `Name`.

## Workflow

Copy this checklist when starting a new app:

- [ ] 1. Confirm target directory (`dest`), display name (`name`), and any custom Go module / bundle ID.
- [ ] 2. Run `create-app` with `--dry-run` to inspect resolved identifiers and template root.
- [ ] 3. Run `create-app` with `--verify` (and `--git-init` if requested) to copy, rename, and run offline Go checks.
- [ ] 4. Inside the new repository, read `AGENTS.md`, `DESIGN.md`, `docs/ARCHITECTURE.md`, and `docs/STATE_INVARIANTS.md` before writing domain code.
- [ ] 5. Propose the smallest end-to-end vertical slice, identify state ownership and regression fences, and update `docs/PARITY.md` as features land.

## Non-negotiable guardrails

- **Pure Go, `CGO_ENABLED=0` always.** Zero `import "C"`, Electron, WebView, or Node runtime.
- **Unidirectional boundaries:** `internal/components` never imports `internal/ui` or `internal/core`; `cmd/<slug>-serve` and `internal/core` never import GUI packages.
- **Never block UI frames:** Run disk/network/subprocess work off-thread and apply short state updates via `win.Update`.
- **Stable keys & state invariants:** Key rows by `SendKey -> RowKey`, never by index or localized text; reconcile snapshots using pre-fetch `requestedAt` and tombstones.
- **Design & i18n discipline:** Read `DESIGN.md` before UI edits; keep `en` and `zh-Hans` catalogs in parity; keep screenshots outside the repo via `<PREFIX>SCREENSHOT_DIR`.
- **Postmortem-first & forward-only migrations:** Search `docs/postmortem/` before fixing recurring issues and add a regression fence to every incident fix.

## Reference

- Parameter derivation rules, optional modules (`libghostty-vt`, pure-Go SQLite, WASM companion, remote sync), and troubleshooting: see [REFERENCE.md](REFERENCE.md).
- For web/cloud agents without local skill folders (e.g. ChatGPT Projects, Doubao Web): copy [PORTABLE_PROMPT.md](PORTABLE_PROMPT.md).
