#!/usr/bin/env bash
# Testa a busca por gênero offline: parser, normalização e encadeamento.
set -euo pipefail

root=$(cd -- "$(dirname -- "$(readlink -f -- "$0")")/.." && pwd)
fix="$root/tests/fixtures"
falhas=0

ok() { printf '  ok   %s\n' "$1"; }
fail() { printf '  FALHA %s\n' "$1"; printf '        esperado: %q\n        obtido:   %q\n' "${2-}" "${3-}"; falhas=$((falhas + 1)); }
esperar() {
    if [ "$2" = "$3" ]; then ok "$1"; else fail "$1" "$2" "$3"; fi
}

printf 'Busca por gênero\n'

generos=$("$root/src/anibr-genres" list)
esperar 'lista tem 18 gêneros' '18' "$(printf '%s\n' "$generos" | wc -l)"
if printf '%s\n' "$generos" | grep -Fxq 'Slice of Life'; then
    ok 'gênero com espaço preservado'
else
    fail 'gênero com espaço preservado' 'Slice of Life' "$generos"
fi

saida=$(ANIBR_GENRES_SOURCE="$fix/genres.html" "$root/src/anibr-genres" search Action)
esperado=$'111:showA:11\tEnglish A\n222:showB:22\tRomaji B'
esperar 'parser: inglês e fallback romaji' "$esperado" "$saida"

saida=$(ANIBR_GENRES_SOURCE="$fix/genres.html" "$root/src/anibr-genres" search 'slice of life' 2>/dev/null || true)
esperar 'normalização case-insensitive' "$esperado" "$saida"

if ANIBR_GENRES_SOURCE="$fix/genres.html" "$root/src/anibr-genres" search Foo >/dev/null 2>&1; then
    fail 'gênero inválido falha' 'código != 0' 'código 0'
else
    ok 'gênero inválido falha'
fi

# --- encadeamento com ani-cli falso ---------------------------------------
log=$(mktemp)
mlog=$(mktemp)
trap 'rm -f "$log" "$mlog"' EXIT

run_ani() {
    : >"$log"
    : >"$mlog"
    ANIBR_STUB_LOG="$log" ANIBR_SMOKE_MENU_LOG="$mlog" \
        ANIBR_ANI_CLI="$root/tests/bin/ani-cli-stub" \
        ANI_CLI_MENU="$root/tests/bin/menu-stub" \
        ANIBR_GENRES_SOURCE="$fix/genres.html" \
        "$root/bin/anibr" "$@"
}

run_ani --genre Action -e 1
if grep -q 'args=-S 1 -e 1 English A' "$log"; then
    ok 'gênero por argumento chega ao ani-cli'
else
    fail 'gênero por argumento chega ao ani-cli' 'args=-S 1 -e 1 English A' "$(cat "$log")"
fi
if grep -q 'exact=1' "$log"; then
    ok 'exporta ANI_CLI_EXACT=1'
else
    fail 'exporta ANI_CLI_EXACT=1' 'exact=1' "$(cat "$log")"
fi

# Regressão: sem --genre, os argumentos precisam chegar intactos.
: >"$log"
ANIBR_STUB_LOG="$log" ANIBR_ANI_CLI="$root/tests/bin/ani-cli-stub" \
    "$root/bin/anibr" naruto -e 1 >/dev/null
if grep -qx 'args=naruto -e 1' "$log"; then
    ok 'modo título repassa os argumentos'
else
    fail 'modo título repassa os argumentos' 'args=naruto -e 1' "$(cat "$log")"
fi

run_ani --genre=Romance
if grep -q 'args=-S 1 English A' "$log" && ! grep -q 'Select genre' "$mlog"; then
    ok '--genre=Romance vai direto aos resultados'
else
    fail '--genre=Romance vai direto aos resultados' 'sem seletor de gênero' "$(cat "$mlog")"
fi

run_ani --genre
if grep -q 'Select genre: ' "$mlog" && grep -q 'Select anime: ' "$mlog" && grep -q 'args=-S 1 English A' "$log"; then
    ok 'sem argumento abre o seletor de gênero'
else
    fail 'sem argumento abre o seletor de gênero' '2 menus + ani-cli' "$(cat "$mlog"; cat "$log")"
fi

: >"$log"
if ANIBR_STUB_LOG="$log" ANIBR_ANI_CLI="$root/tests/bin/ani-cli-stub" \
    ANI_CLI_MENU="$root/tests/bin/menu-none" ANIBR_GENRES_SOURCE="$fix/genres.html" \
    "$root/bin/anibr" --genre Action >/dev/null 2>&1; then
    fail 'cancelar não chama o ani-cli' 'código != 0' 'código 0'
else
    if [ ! -s "$log" ]; then
        ok 'cancelar não chama o ani-cli'
    else
        fail 'cancelar não chama o ani-cli' 'log vazio' "$(cat "$log")"
    fi
fi

if ANIBR_STUB_LOG="$log" ANIBR_ANI_CLI="$root/tests/bin/ani-cli-stub" \
    ANI_CLI_MENU="$root/tests/bin/menu-stub" ANIBR_GENRES_SOURCE="$fix/genres.html" \
    "$root/bin/anibr" --genre Action -S 2 >/dev/null 2>&1; then
    fail 'conflito com -S falha' 'código 2' 'código 0'
else
    ok 'conflito com -S falha'
fi

printf '\n'
if [ "$falhas" -eq 0 ]; then
    printf 'Gêneros OK\n'
else
    printf '%d falha(s)\n' "$falhas"
    exit 1
fi
