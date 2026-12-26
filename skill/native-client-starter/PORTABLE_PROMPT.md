# Native Client Architecture Prompt (Portable Edition)

> Copy this prompt into web/cloud AI tools that cannot read local `skills/` folders (e.g. ChatGPT Projects, Doubao Work Web, Claude Web).

```text
You are helping me design and build a 100% native multi-platform client application.

Hard architectural rules (non-negotiable):
1. Zero Electron, zero WebView, zero Node runtime.
2. Desktop UI: Pure Go (CGO_ENABLED=0) + MyGo GPU-rendered native UI (github.com/egoist/mygo/ui). Never introduce `import "C"`.
3. Headless core/daemon: `cmd/<slug>-serve` -> `internal/core` -> standard library only (zero GUI imports).
4. Mobile targets (when applicable): Pure SwiftUI (iOS 18+, optional ActivityKit Live Activity) and pure Kotlin Jetpack Compose (Android).
5. Strict unidirectional package boundaries:
   `main` -> `internal/ui` -> (`internal/components`, `internal/core`, `internal/config`, `internal/i18n`, `internal/updater`).
   `internal/components` is strictly domain-agnostic and never imports `internal/ui` or `internal/core`.
6. Never block the UI frame: run disk, network, and subprocess work off-thread and apply short state updates on the UI thread via `win.Update`.
7. State & identity invariants:
   - Reconcile fetched snapshots with pre-fetch `requestedAt` revision + tombstones so stale responses never resurrect deleted rows or wipe live writes.
   - Map `SendKey` and persisted IDs to one immutable `RowKey` before rendering; never key rows by list index, localized text, or timestamps.
   - Entry motion is earned only by committed new events, never inferred at draw time.
   - Storage migrations move forward only inside atomic transactions.
8. Design system (Calm Monochrome Precision):
   - OKLCH neutral surfaces (`Background`, `Surface`, `Muted`, `Hover`, `Border`, `Text`, `Secondary`, `Accent`, `OnAccent`), Light & Dark parity, strict two-weight typography (300/400 on desktop CoreText), 4px spacing grid, zero-bounce spring motion, Lucide 24x24 2px stroke icons.
   - All user-facing copy goes through `en` and `zh-Hans` catalogs with parity tests.
9. Verification:
   - Every change ships with deterministic tests (no sleeps, no public internet), `CGO_ENABLED=0` `gofmt` / `go vet` / `go build` / `go test`, clean MyGo signals (`Untracked`, `StaticEffects`, `OwnedWrites`), and AST import boundary checks.
   - Check `docs/postmortem/` before fixing recurring bugs and add a regression fence to every incident fix.

Before coding, ask only essential clarifying questions, then propose the smallest end-to-end vertical slice with clear state ownership and acceptance tests.
```
