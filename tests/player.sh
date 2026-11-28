#!/usr/bin/env bash
# Testa o wrapper de player com um mpv falso, sem abrir vídeo.
set -euo pipefail

root=$(cd -- "$(dirname -- "$(readlink -f -- "$0")")/.." && pwd)
log=$(mktemp)
trap 'rm -f "$log"' EXIT

PLAYER="$root/src/anibr-mpv"
command -v "$PLAYER" >/dev/null || {
    printf 'player: %s não é executável\n' "$PLAYER" >&2
    exit 1
}

PATH="$root/tests/bin:$PATH" \
ANIBR_SMOKE_PLAYER_LOG="$log" \
"$PLAYER" --referrer=https://megaplay.buzz/ --force-media-title="Naruto Episode 1" \
    "https://example.invalid/index.m3u8"

falhas=0
check() {
    if grep -q -- "$1" "$log"; then
        printf '  ok   %s\n' "$2"
    else
        printf '  FALHA %s\n' "$2"
        falhas=$((falhas + 1))
    fi
}

printf 'Wrapper de player\n'
check 'extension_picky=0' 'desliga a checagem de extensão'
check -- '--referrer=https://megaplay.buzz/' 'repassa referrer'
check 'force-media-title=Naruto Episode 1' 'repassa título com espaços'
check 'https://example.invalid/index.m3u8' 'repassa URL'

# O ani-cli escolhe o ramo do player por `*mpv*` no caminho; sem isso ele
# cai no ramo genérico e perde referrer/Origin (→ HTTP 403).
case "$(basename "$PLAYER")" in
    *mpv*) printf '  ok   nome do wrapper contém "mpv"\n' ;;
    *) printf '  FALHA nome do wrapper contém "mpv"\n'; falhas=$((falhas + 1)) ;;
esac

traco=$(PATH="$root/tests/bin:$PATH" env -u ANI_CLI_PLAYER ANIBR_ANI_CLI=/bin/true bash -x "$root/bin/anibr" -V 2>&1 || true)
if printf '%s' "$traco" | grep -q 'ANI_CLI_PLAYER=.*anibr-mpv'; then
    printf '  ok   bin/anibr exporta o wrapper\n'
else
    printf '  FALHA bin/anibr exporta o wrapper\n'
    falhas=$((falhas + 1))
fi

printf '\n'
if [ "$falhas" -eq 0 ]; then
    printf 'Player OK\n'
else
    printf '%d falha(s)\n' "$falhas"
    exit 1
fi
