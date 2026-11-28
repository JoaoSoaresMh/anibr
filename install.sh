#!/usr/bin/env bash
# Cria os symlinks em ~/.local/bin (idempotente).
set -eu

root=$(cd -- "$(dirname -- "$(readlink -f -- "$0")")" && pwd)
dest="$HOME/.local/bin"
mkdir -p "$dest"

ln -sfn "$root/bin/ani" "$dest/ani"
ln -sfn "$root/src/ani-menu.sh" "$dest/ani-menu"

printf 'instalado:\n  %s -> %s\n  %s -> %s\n' \
    "$dest/ani" "$root/bin/ani" \
    "$dest/ani-menu" "$root/src/ani-menu.sh"
