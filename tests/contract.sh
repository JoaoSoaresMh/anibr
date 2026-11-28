#!/usr/bin/env bash
# Testes de contrato do anibr-menu (offline, sem rede e sem TUI interativa).
# Roda a mesma suíte contra o protótipo fzf e o binário Go, quando presentes.
set -euo pipefail

root=$(cd -- "$(dirname -- "$(readlink -f -- "$0")")/.." && pwd)
fix="$root/tests/fixtures"
falhas=0

ok() { printf '  ok   %s\n' "$1"; }
fail() { printf '  FALHA %s\n' "$1"; printf '        esperado: %q\n        obtido:   %q\n' "${2-}" "${3-}"; falhas=$((falhas + 1)); }

esperar() {
    local nome=$1 esperado=$2 obtido=$3
    if [ "$obtido" = "$esperado" ]; then ok "$nome"; else fail "$nome" "$esperado" "$obtido"; fi
}

run_suite() {
    local menu=$1 label=$2 antes=$falhas

    printf '\n[%s]\n' "$label"

    menu_filter() {
        local fixture=$1 filtro=$2 prompt=$3
        "$menu" --filter "$filtro" "$prompt" <"$fixture"
    }

    out=$(menu_filter "$fix/anime-list.stdin" 'Shippuden' 'Select anime: ')
    esperar 'anime: devolve a linha completa' '2 Naruto: Shippuden' "$out"

    out=$(menu_filter "$fix/episodes.stdin" '^7$' 'Select episode: ')
    esperar 'episódio: devolve só o número' '7' "$out"

    out=$(menu_filter "$fix/quality.stdin" '^720p$' 'Select Quality: ')
    esperar 'qualidade: devolve o valor' '720p' "$out"

    out=$(menu_filter "$fix/postplay.stdin" '^quit$' 'Playing episode 1 of Naruto... ')
    esperar 'pós-play: devolve a ação' 'quit' "$out"

    linha_com_espaco=$(menu_filter "$fix/anime-list.stdin" 'Boruto' 'Select anime: ')
    if printf '%s' "$linha_com_espaco" | grep -Fxq '3 Boruto: Naruto Next Generations'; then
        ok 'título com espaços preservado'
    else
        fail 'título com espaços preservado' '3 Boruto: Naruto Next Generations' "$linha_com_espaco"
    fi

    if printf '%s' "$linha_com_espaco" | grep -q 'Select anime'; then
        fail 'prompt fora do stdout' '(sem prompt)' "$linha_com_espaco"
    else
        ok 'prompt fora do stdout'
    fi

    out=$(ANIBR_MENU_TEXT_SOURCE="$fix/search.txt" "$menu" 'Search anime: ' </dev/null)
    esperar 'modo texto: lê a query' 'naruto' "$out"

    set +e
    out=$(menu_filter "$fix/anime-list.stdin" 'zzzz-nao-existe' 'Select anime: ')
    rc=$?
    set -e
    if [ "$rc" -ne 0 ] && [ -z "$out" ]; then
        ok 'cancelamento: stdout vazio e código != 0'
    else
        fail 'cancelamento: stdout vazio e código != 0' 'código != 0, saída vazia' "código=$rc saída=$out"
    fi

    if [ "$falhas" -eq "$antes" ]; then
        printf '  -- %s OK --\n' "$label"
    fi
}

printf 'Contrato do anibr-menu\n'
run_suite "$root/src/anibr-menu.sh" 'protótipo fzf'

if [ -x "$root/bin/anibr-menu" ]; then
    run_suite "$root/bin/anibr-menu" 'TUI Go'
else
    printf '\n[TUI Go]\n  pulado: bin/anibr-menu não existe (rode ./build.sh)\n'
fi

printf '\n'
if [ "$falhas" -eq 0 ]; then
    printf 'Contrato OK\n'
else
    printf '%d falha(s)\n' "$falhas"
    exit 1
fi
