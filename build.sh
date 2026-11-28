#!/usr/bin/env bash
# Compila a TUI em Go para bin/ani-menu.
set -eu

root=$(cd -- "$(dirname -- "$(readlink -f -- "$0")")" && pwd)
cd "$root"

command -v go >/dev/null || {
    printf 'build: Go não encontrado no PATH\n' >&2
    exit 1
}

mkdir -p bin
go build -trimpath -ldflags '-s -w' -o bin/ani-menu ./cmd/ani-menu
printf 'build: bin/ani-menu (%s)\n' "$(du -h bin/ani-menu | cut -f 1)"
