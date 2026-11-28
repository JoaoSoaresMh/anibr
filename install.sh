#!/usr/bin/env bash
# Cria os symlinks em ~/.local/bin (idempotente).
# Prefere a TUI em Go; cai para o protótipo fzf se o Go não estiver disponível.
set -eu

root=$(cd -- "$(dirname -- "$(readlink -f -- "$0")")" && pwd)
dest="$HOME/.local/bin"
mkdir -p "$dest"

if [ -x "$root/build.sh" ]; then
    if "$root/build.sh"; then
        menu="$root/bin/anibr-menu"
    else
        printf 'install: build Go falhou; usando o protótipo fzf\n' >&2
        menu="$root/src/anibr-menu.sh"
    fi
else
    menu="$root/src/anibr-menu.sh"
fi

ln -sfn "$root/bin/anibr" "$dest/anibr"
ln -sfn "$menu" "$dest/anibr-menu"

# Remove os symlinks antigos deste projeto (ani/ani-menu), sem tocar em outros.
for legacy in ani ani-menu; do
    if [ -L "$dest/$legacy" ]; then
        target=$(readlink -f "$dest/$legacy" 2>/dev/null || true)
        case "$target" in
            "$root"/*|*/ani-cli-ui/*) rm -f "$dest/$legacy" ;;
        esac
        [ -e "$dest/$legacy" ] || rm -f "$dest/$legacy"
    fi
done

printf 'instalado:\n  %s -> %s\n  %s -> %s\n  home: %s\n' \
    "$dest/anibr" "$root/bin/anibr" \
    "$dest/anibr-menu" "$menu" \
    "$root/bin/anibr-home"
