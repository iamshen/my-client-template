# Architecture

## Current graph

```text
main → internal/ui → components → MyGo ui/style
  │         ├─ i18n → embedded catalogs + MyGo CLDR
  └─────────┴─ config → JSON file
cmd/myclient-serve → core → standard library
updater → standard library
SwiftUI / Compose → platform store
```

Arrows mean imports. Keep platform adapters at the edges. The two Go processes run independently. The daemon owns an Engine and serves GET /health on loopback. Status snapshots are immutable values. Subscribe before taking a snapshot, ignore older revisions and cancel subscriptions when leaving. EventBus keeps the most recent complete snapshot per subscriber. It cannot guarantee delivery of every transition.

## Concurrency and storage

Only the UI thread mutates view signals. Capture inputs before starting a worker, propagate cancellation, then use win.Update to apply results if the view and request generation are still current. Avoid blocking UI work even during shutdown. The single desktop preference writer coalesces snapshots, syncs a same-directory temporary file, renames it and drains after App.Run. Use one writer per path. A failed load must not replace the original.

For larger datasets, evaluate github.com/ncruces/go-sqlite3/driver with its embed package in a separate storage adapter. This optional dependency is absent by default. Open via database/sql, serialize migrations before serving and back up first. For each unapplied numbered migration, begin a transaction, execute schema and data changes, advance PRAGMA user_version and commit. Roll back on error and refuse unknown future versions. Keep shipped steps immutable. Test every supported historical fixture, interrupted upgrade and repeat startup.

## Optional native terminal

Isolate github.com/egoist/mygo/plugins/terminal in a desktop-only build-tagged adapter. Package the matching libghostty-vt dynamic library for each OS and architecture after license and checksum review. Follow the pinned plugin's library search paths, verify terminal.LibraryPath and fail gracefully if unavailable. Create terminal.New(terminal.Options{}) once outside draw, mount terminal.View(term) in a bounded area and call term.Close() on teardown. Preserve CGO_ENABLED=0. Do not ship a shell or library by default.

## Optional browser companion

Create a separate cmd/companion entry with js && wasm build constraints importing only portable state logic. Build with `GOOS=js GOARCH=wasm CGO_ENABLED=0 go build -o companion.wasm ./cmd/companion` after adding it. Serve application/wasm and the matching Go wasm_exec.js from the same trusted origin. Use a browser transport adapter. Keep native window code, filesystem and terminal plugins out of this target. Desktop never embeds a browser.

## Future sync blueprint

Desktop and mobile authenticate to the daemon directly or through an outbound TLS relay. Bind short-lived credentials to device and account, authorize each operation and avoid plaintext data at the relay. Start with a versioned snapshot and cursor, then stream ordered revisions via an authenticated WebSocket. Deduplicate commands by SendKey, persist the result and outbox atomically, and acknowledge only after commit. Resume from the last applied cursor with bounded retry and jitter. On gaps or reset, fetch a fresh snapshot following [state invariants](STATE_INVARIANTS.md). A durable replay log is required for deltas. The local coalescing bus alone cannot implement replay.
