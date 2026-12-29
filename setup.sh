#!/usr/bin/env bash
set -Eeuo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$ROOT"

if ! command -v go >/dev/null 2>&1; then
  if command -v pkg >/dev/null 2>&1; then
    echo "Installing Go for Termux..."
    pkg install -y golang
  else
    echo "Go 1.23 or newer is required. Install Go, then run this script again." >&2
    exit 1
  fi
fi

version="$(go env GOVERSION | sed 's/^go//')"
major="${version%%.*}"
rest="${version#*.}"
minor="${rest%%.*}"
if (( major < 1 || (major == 1 && minor < 23) )); then
  echo "Pontos requires Go 1.23 or newer; found go$version." >&2
  exit 1
fi

if [[ -n "${PREFIX:-}" && -d "$PREFIX/bin" ]]; then
  install_dir="$PREFIX/bin"
else
  install_dir="$HOME/.local/bin"
  mkdir -p "$install_dir"
fi

echo "Resolving Pontos dependencies..."
go mod tidy

echo "Running Pontos tests..."
go test ./...

echo "Building Pontos..."
go build -o "$install_dir/pontos" ./cmd/pontos

echo
echo "Pontos is installed at: $install_dir/pontos"
echo "Try: pontos --help"
if [[ -z "${PREFIX:-}" ]]; then
  case ":$PATH:" in
    *":$install_dir:"*) ;;
    *) echo "Add $install_dir to PATH to run 'pontos' from anywhere." ;;
  esac
fi
