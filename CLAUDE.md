# Agent entry point

[AGENTS.md](AGENTS.md) is authoritative. Read it first, including its incident workflow.

With CGO_ENABLED=0 and GOPROXY=off set as in README, use `go run .`, `go run ./cmd/myclient-serve --version`, `gofmt -l .`, `go vet ./...`, `go build ./...` and `go test -count=1 ./...`.
