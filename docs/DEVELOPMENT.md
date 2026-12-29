# Development

## Local setup

```sh
go version
go mod tidy
gofmt -w ./cmd ./internal
go test ./...
go vet ./...
go build -o pontos ./cmd/pontos
```

## Termux

Install Go in Termux, clone the repository, and run the local setup commands. The database defaults to `$HOME/.pontos/pontos.db`. Keep the data directory private; it may contain personal conversation-derived information as the project grows.

## Current CLI

```sh
pontos help
pontos memory retain --type user --content "Prefers practical explanations" --source manual
pontos memory retain --type inference --content "May prefer X" --source reflection --confidence 0.45
pontos memory recall "practical explanations"
```

The CLI is intentionally small. The current recall implementation is lexical and should not be mistaken for the planned associative retrieval engine.

## Testing Android compatibility

```sh
GOOS=android GOARCH=arm64 go build ./cmd/pontos
```

Cross-compilation is a useful check, not a substitute for running the binary in the actual Termux environment.
