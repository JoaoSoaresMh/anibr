#!/usr/bin/env bash
# Compila a TUI em Go para bin/anibr-menu.
set -eu

root=$(cd -- "$(dirname -- "$(readlink -f -- "$0")")" && pwd)
cd "$root"

command -v go >/dev/null || {
    printf 'build: Go não encontrado no PATH\n' >&2
    exit 1
}

mkdir -p bin
go build -trimpath -ldflags '-s -w' -o bin/anibr-menu ./cmd/anibr-menu
go build -trimpath -ldflags '-s -w' -o bin/anibr-home ./cmd/anibr-home
printf 'build: bin/anibr-menu (%s), bin/anibr-home (%s)\n' \
    "$(du -h bin/anibr-menu | cut -f 1)" "$(du -h bin/anibr-home | cut -f 1)"
