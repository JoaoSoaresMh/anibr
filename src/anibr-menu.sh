#!/usr/bin/env bash
# anibr-menu: implementa o contrato ANI_CLI_MENU do ani-cli 5.2.
# stdin = itens; argv = [flags extras...] "prompt"; stdout = seleção crua.
set -u

if [ "$#" -lt 1 ]; then
    printf 'uso: anibr-menu [flags...] <prompt>\n' >&2
    exit 2
fi

prompt="${!#}"
extra=("${@:1:$#-1}")

palette="bg:#36283d,fg:#cedaeb,hl:#8BB8E9,fg+:#36283d,bg+:#8BB8E9,hl+:#36283d,info:#8BB8E9,prompt:#8BB8E9,pointer:#a9e0b4,marker:#a9e0b4,spinner:#8BB8E9,header:#b8c6da,border:#60486d,label:#8BB8E9,query:#cedaeb,disabled:#7d8598"

case "$prompt" in
    *"Select episode"*)
        hint="Enter escolhe · Tab marca · Tab+Enter define intervalo · Esc sai"
        multi=(--multi)
        preview='echo; echo "  Episódio {}"; echo; echo "  Tab + Enter seleciona o intervalo"'
        ;;
    *"Select anime"*)
        hint="Enter abre os episódios · / filtra · Esc sai"
        multi=()
        preview='echo; echo "  {}"; echo; echo "  Enter para ver os episódios"'
        ;;
    *"Select Quality"*)
        hint="Enter aplica a qualidade · Esc mantém a atual"
        multi=()
        preview='echo; echo "  Qualidade: {}"'
        ;;
    *"Playing episode"*)
        hint="Enter executa a ação · Esc encerra"
        multi=()
        preview='echo; echo "  Ação: {}"'
        ;;
    *)
        hint="Enter escolhe · / filtra · Esc sai"
        multi=()
        preview='echo; echo "  {}"'
        ;;
esac

text_mode() {
    local entrada q
    entrada="${ANIBR_MENU_TEXT_SOURCE:-}"
    printf '\n  \033[38;2;139;184;233m%s\033[0m\n' "${prompt% }" >&2
    printf '  \033[38;2;169;224;180m❯\033[0m ' >&2
    if [ -n "$entrada" ] && [ -r "$entrada" ]; then
        IFS= read -r q <"$entrada"
    elif exec 3</dev/tty 2>/dev/null; then
        IFS= read -r q <&3
        exec 3<&-
    else
        IFS= read -r q
    fi
    printf '%s\n' "$q"
}

if [ -t 0 ]; then
    text_mode
    exit 0
fi

mapfile -t linhas
if [ "${#linhas[@]}" -eq 0 ]; then
    text_mode
    exit 0
fi

saida=$(printf '%s\n' "${linhas[@]}" | fzf \
    --reverse --cycle --height=90% \
    --border=rounded --border-label=" ani-cli " --border-label-pos=2 \
    --margin=1 --padding=1 --info=inline \
    --prompt=" $prompt " \
    --header="$hint" --header-first \
    --color="$palette" \
    --preview="$preview" --preview-window="right,40%,border-left,wrap" \
    "${multi[@]}" "${extra[@]}")
rc=$?
printf '%s' "$saida"
exit "$rc"
