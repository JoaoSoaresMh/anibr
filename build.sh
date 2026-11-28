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
go build -trimpath -ldflags '-s -w' -o bin/ani-home ./cmd/ani-home
printf 'build: bin/ani-menu (%s), bin/ani-home (%s)\n' \
    "$(du -h bin/ani-menu | cut -f 1)" "$(du -h bin/ani-home | cut -f 1)"
