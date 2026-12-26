# Engineering rules for all agents

## Before editing

Read HANDOFF.MD when present. Search docs/postmortem/ by symptom, package and state transition before changing code. Read the relevant ADR and [state invariants](docs/STATE_INVARIANTS.md). Identify existing user changes, define an observable outcome and keep unrelated work intact. Preserve reusable findings in HANDOFF.MD.

## Hard rules

- Use CGO_ENABLED=0 for all Go commands. No import "C", Electron, WebView, Node runtime, generated web shell or platform bridge requiring C compilation. Keep the default graph minimal.
- main.go owns window lifecycle, native menu and I/O orchestration. internal/ui composes screens from internal/components, config and i18n. Components own common controls and tokens and may depend on MyGo, never internal/ui or core. Look for a reusable component before adding local UI.
- cmd/myclient-serve → internal/core → standard library. No GUI imports, including transitive dependencies. Keep config, i18n and updater independent of screens. Mobile targets live under mobile/ios and mobile/android. Never share mutable UI state between processes.
- Keep disk, network, locks and waits out of draws and input handlers. Compute immutable snapshots off-thread, post short changes via win.Update, cancel stale work and drain workers after the event loop. Never block inside win.Update.
- Use stable unique element keys, e.g. c.Key(row.ID) on a component element. Never use index, localized text or current time. Resolve SendKey and persisted IDs to one RowKey before rendering. Grant entry animation only on a new event.
- All user copy goes through catalogs or platform localization. Update en and zh-Hans keys and placeholders together. Check accessible names, keyboard navigation, reduced motion and contrast against DESIGN.md.
- Capture only with MYCLIENT_SCREENSHOT_DIR outside the repository. Never commit private data, screenshots, signing material or build outputs.
- Storage versions only move forward. Never edit a shipped migration. Reject newer unknown schemas without overwriting data. Commit data and version together, publish events after commit. Add a regression fence to every incident fix.

## Parity and delivery

Use docs/PARITY.md to record behavior and justified gaps across Desktop, Headless, iOS and Android. Share state semantics, identity, error handling and tokens. Use native platform interaction patterns. Record breaking contract changes in docs/adr and CHANGELOG.md.

Desktop and daemon ship together as vMAJOR.MINOR.PATCH with optional SemVer prerelease. Use ios-v…, android-v… or mobile-v… independently for mobile notes. Mobile tags never move Latest. Do not tag, publish or push without authorization. Development version is dev.

## Commands and verification checklist

Set CGO_ENABLED=0 and GOPROXY=off with a warm cache. Run `go run .` or `go run ./cmd/myclient-serve --version`. See README for shell syntax.

- [ ] `gofmt -l .` empty, `go vet ./...`, `go build ./...`, `go test -v -count=1 ./...` pass without sleeps, remote services or public internet.
- [ ] Check AST boundaries, catalog parity, light/dark and both languages. Require empty Untracked, StaticEffects and OwnedWrites. Exercise keyboard and pointer paths.
- [ ] Build both binaries for darwin/arm64, linux/amd64 and windows/amd64. Use a temporary output path. Verify affected native targets separately.
- [ ] Review changes and artifact hygiene. Distinguish static checks, headless tests, device runs and actual releases. Report remaining gaps.
