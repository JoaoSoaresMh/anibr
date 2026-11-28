#!/usr/bin/env bash
# Teste de fumaça: wrapper + ani-cli + player falso, sem abrir vídeo.
# Requer rede (Miruro/Cloudflare). Não faz parte do contrato offline.
set -euo pipefail

root=$(cd -- "$(dirname -- "$(readlink -f -- "$0")")/.." && pwd)
query="${1:-naruto}"
out_log=$(mktemp)
player_log=$(mktemp)
menu_log=$(mktemp)
trap 'rm -f "$out_log" "$player_log" "$menu_log"' EXIT

export PATH="$root/tests/bin:$PATH"
export ANI_CLI_MENU="$root/tests/bin/menu-stub"
export ANI_CLI_PLAYER="$root/tests/bin/mpv"
export ANIBR_SMOKE_QUERY="$query"
export ANIBR_SMOKE_PLAYER_LOG="$player_log"
export ANIBR_SMOKE_MENU_LOG="$menu_log"

cmd="env ANI_CLI_MENU='$ANI_CLI_MENU' ANI_CLI_PLAYER='$ANI_CLI_PLAYER' ANIBR_SMOKE_QUERY='$ANIBR_SMOKE_QUERY' ANIBR_SMOKE_PLAYER_LOG='$player_log' ANIBR_SMOKE_MENU_LOG='$menu_log' PATH='$PATH' '$root/bin/anibr' -S 1 -e 1"
if ! timeout 120 script -qec "stty cols 100 rows 30; $cmd" /dev/null >"$out_log" 2>&1; then
    printf 'FALHA: execução terminou com erro\n' >&2
    sed 's/\x1b\[[0-9;]*m//g' "$out_log" | tail -20 >&2
    exit 1
fi

saida=$(sed 's/\x1b\[[0-9;]*m//g' "$out_log")
player=$(cat "$player_log")
menu=$(cat "$menu_log")

falhas=0
check_out() {
    if printf '%s' "$saida" | grep -q -- "$1"; then
        printf '  ok   %s\n' "$2"
    else
        printf '  FALHA %s\n' "$2"
        falhas=$((falhas + 1))
    fi
}

check_player() {
    if printf '%s' "$player" | grep -q -- "$1"; then
        printf '  ok   %s\n' "$2"
    else
        printf '  FALHA %s\n' "$2"
        falhas=$((falhas + 1))
    fi
}

printf 'Smoke test (query: %s)\n' "$query"
check_out 'miruro links fetched' 'fontes resolvidas'
check_player 'http' 'URL passada ao player'
check_player 'force-media-title' 'título repassado'
check_player 'referrer' 'referrer repassado'
if printf '%s' "$menu" | grep -q 'Playing episode 1 of'; then
    printf '  ok   menu pós-play aberto\n'
else
    printf '  FALHA menu pós-play aberto\n'
    falhas=$((falhas + 1))
fi

printf '\n'
if [ "$falhas" -eq 0 ]; then
    printf 'Smoke OK\n'
else
    printf '%d falha(s)\n' "$falhas"
    exit 1
fi
