# Módulo: Menu e Contrato de UI

## O que é

As duas funções que concentram toda a interação: `menu()` (executa o programa de menu) e `nth()` (normaliza listas, chama o menu e converte a escolha em dados).

## Para que serve

É o único ponto de extensão de UI do ani-cli. Com um executável em `ANI_CLI_MENU` que respeite o protocolo, a interface inteira (busca, resultados, episódios, qualidade e pós-play) pode ser substituída sem tocar no script.

## Onde está

- `/usr/bin/ani-cli` linhas 9–16 (`menu`)
- `/usr/bin/ani-cli` linhas 19–35 (`nth`)
- Chamadas: linhas 629–650 (busca/anime), 652 (episódios), 680 (qualidade), 694 (pós-play)

## Do que depende

- [[Modulo CLI e Configuracao]] — define `menu_program` e `menu_extra_flags`
- [[Modulo Camada Miruro]] — fornece as listas exibidas
- [[Contrato do Menu]] — especificação detalhada do protocolo

## Quem depende dele

- [[Fluxo Busca e Selecao]] — três menus em sequência
- [[Fluxo Reproducao]] — menu de qualidade e menu pós-episódio
- [[Plano de Implementacao]] — Fase 1 entrega o `anibr-menu` (TUI Go + fallback fzf)

---

## Como funciona

### 1. Despacho por programa (linhas 9–16)

```bash
menu() {
  case "$menu_program" in
    fzf)   fzf --reverse --cycle --prompt "$1" $2 $3 ;;
    rofi)  rofi -sort -dmenu -i -p "$1" $2 $3 ;;
    dmenu) dmenu -l 20 -p "$1" $3 ;;
    *)     "$menu_program" $3 "$1" ;;
  esac
}
```

O caso `*)` é o hook: o programa recebe `[flags extras...] "prompt"` como argumentos, os itens no stdin e deve devolver a(s) linha(s) escolhida(s) no stdout.

### 2. Normalização no `nth` (linhas 19–35)

- Lê o stdin inteiro em `_stdin`; vazio → retorna 1 (o chamador decide).
- Uma única linha → devolve direto, sem menu.
- Várias linhas → `cut -f 1,3 | tr '\t' ' '` (mostra número/ID parcial + título) e chama `menu`.
- A escolha é cortada em `cut -d " " -f 1`; se houver várias linhas (intervalo), usa a primeira e a última para montar o range.
- Depois mapeia de volta para a linha original via `grep`/`sed`.

### 3. O que cada menu recebe

- Busca: stdin vazio; o esperado no stdout é a query digitada (linha 634).
- Animes: linhas `N título` (o ID real fica oculto).
- Episódios: números, uma por linha.
- Qualidade: `1080p`, `720p`, `default`…
- Pós-play: `next`, `replay`, `previous`, `select`, `change_quality`, `quit`.

### 4. Multi-seleção

`menu_multi_flag` só é preenchido para `fzf` (`-m`, linha 593) e `rofi` (`-multi-select`). No caso custom ele vai vazio; o programa precisa decidir sozinho como permitir intervalo. A TUI habilita marcas apenas na tela de episódios (detectada pelo prompt) e emite as linhas marcadas em ordem. O `nth` aceita várias linhas e interpreta como range inclusivo.

## O que pode quebrar se for alterado

1. **Seleção com texto extra**: imprimir algo além da linha recebida (banner, cor, sufixo) faz `cut -d " " -f 1` falhar e o script morrer em "Invalid episode selection".
2. **Range invertido**: devolver as linhas fora de ordem faz `sed -n '/inicio/,/fim/p'` produzir vazio.
3. **Menu sem modo texto**: stdin vazio é a pergunta "Search anime:"; se o programa não implementar entrada de texto, a busca nunca começa.
4. **Exit code diferente de 0 ao cancelar**: `nth` ignora o código, mas o chamador pode exibir "Invalid anime selection" em vez de sair limpo.
5. **Assume fzf**: usar `fzf` fixo em vez de respeitar `$menu_program` impede a troca de UI e o fallback `dmenu`/`rofi`.

## Arquivos Relacionados

- `/usr/bin/ani-cli` — [[Modulo Menu e Contrato de UI]]
- `docs/06-Testes/Contrato do Menu.md` — [[Contrato do Menu]]
- `bin/anibr-menu` — [[Modulo UI TUI]]
- `src/anibr-menu.sh` — [[Modulo UI Prototipo]]
- `docs/04-Mudancas/Mapa de Arquivos.md` — [[Mapa de Arquivos]]
