# Maintenance notes

- On Windows the default Go executable can be older than the module. Run `go version` inside this repository and verify `go env CGO_ENABLED GOPROXY` prints 0 and off. Keep the seeded checksums with the module. An extracted module alone may still require a checksum lookup in a fresh project. Verify with `go list -m all` offline and the README checks.
- MyGo beta.2 uses ui.Shortcut for window shortcuts and Element.Key for stable sibling identity. Exercise both via `go test -count=1 ./internal/ui ./internal/components` after updating MyGo.
