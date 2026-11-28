#!/usr/bin/env bash
# Cria os symlinks em ~/.local/bin (idempotente).
# Prefere a TUI em Go; cai para o protótipo fzf se o Go não estiver disponível.
set -eu

root=$(cd -- "$(dirname -- "$(readlink -f -- "$0")")" && pwd)
dest="$HOME/.local/bin"
mkdir -p "$dest"

if [ -x "$root/build.sh" ]; then
    if "$root/build.sh"; then
        menu="$root/bin/ani-menu"
    else
        printf 'install: build Go falhou; usando o protótipo fzf\n' >&2
        menu="$root/src/ani-menu.sh"
    fi
else
    menu="$root/src/ani-menu.sh"
fi

ln -sfn "$root/bin/ani" "$dest/ani"
ln -sfn "$menu" "$dest/ani-menu"

printf 'instalado:\n  %s -> %s\n  %s -> %s\n  home: %s\n' \
    "$dest/ani" "$root/bin/ani" \
    "$dest/ani-menu" "$menu" \
    "$root/bin/ani-home"
