# Módulo: UI Prototipo

## O que é

O protótipo da Fase 1A: `src/anibr-menu.sh`, um menu fzf tematizado que cumpre o contrato `ANI_CLI_MENU`, mais o wrapper `bin/anibr` e o instalador de symlinks.

## Para que serve

Serviu para entregar a UI com risco baixo antes da TUI. Hoje é o **fallback** do `install.sh` (quando Go não está disponível) e o oráculo de paridade: `tests/contract.sh` roda a mesma suíte contra ele e contra `bin/anibr-menu`; os dois precisam passar. A TUI em Go é a implementação principal — ver [[Modulo UI TUI]].

## Onde está

- `src/anibr-menu.sh` — menu (contrato + tema + modo texto)
- `bin/anibr` — wrapper; prefere `bin/anibr-menu` e cai para este script
- `install.sh` — build da TUI + symlinks em `~/.local/bin`
- `tests/contract.sh`, `tests/smoke.sh`, `tests/bin/menu-stub`, `tests/bin/mpv`

## Do que depende

- [[Contrato do Menu]] — especificação do protocolo
- [[Modulo CLI e Configuracao]] — `ANI_CLI_MENU`, `ANI_CLI_MENU_FLAGS`
- `fzf 0.74.4` — renderização e filtro
- [[Modulo Menu e Contrato de UI]] — chamadas reais do ani-cli

## Quem depende dele

- [[Plano de Implementacao]] — 1A concluída, 1B substitui o menu
- [[Plano de Testes]] — fixtures e smoke usam este módulo
- [[Mapa de Arquivos]] — caminhos e symlinks

---

## Como funciona

### 1. Protocolo

`prompt="${!#}"` pega o último argumento; `extra=("${@:1:$#-1}")` guarda as flags. Lê o stdin com `mapfile`; se não houver linhas (ou se stdin for TTY), entra em modo texto. A seleção volta crua no stdout, sem prompt, cor ou prefixo.

### 2. Tema Ayaka

| Token | Valor | Uso |
|---|---|---|
| fundo | `#36283d` | bg |
| texto | `#cedaeb` | fg, query |
| destaque | `#8BB8E9` | hl, prompt, label, info |
| borda | `#60486d` | border |
| seleção | `#36283d` sobre `#8BB8E9` | fg+/bg+ |
| marcador | `#a9e0b4` | pointer/marker |
| cabeçalho | `#b8c6da` | header |

Layout: `--height=90%`, `--border=rounded --border-label=" ani-cli "`, `--margin=1 --padding=1`, preview à direita em 40%.

### 3. Cabeçalhos por tela

O prompt decide o comportamento:

| Prompt contém | Multi | Cabeçalho |
|---|---|---|
| `Select episode` | sim (`--multi`) | Enter escolhe · Tab marca · Tab+Enter intervalo |
| `Select anime` | não | Enter abre episódios · / filtra · Esc sai |
| `Select Quality` | não | Enter aplica · Esc mantém |
| `Playing episode` | não | Enter executa · Esc encerra |

### 4. Modo texto

Com stdin vazio, imprime o prompt em stderr e lê de `ANIBR_MENU_TEXT_SOURCE` (teste), `/dev/tty` (uso real) ou stdin (fallback). Imprime a query no stdout.

### 5. Costuras de teste

- `ANIBR_MENU_TEXT_SOURCE=<arquivo>`: substitui o terminal na leitura da query.
- Flags extras repassadas ao fzf: os testes usam `--filter` para seleção determinística.
- `tests/bin/menu-stub` e `tests/bin/mpv`: isolam o fluxo do ani-cli, com logs em `ANIBR_SMOKE_*_LOG`.

## O que pode quebrar se for alterado

1. **Decoração na saída**: adicionar ícone/prefixo no stdout quebra `cut -d " " -f 1` em `nth` e a seleção vira inválida.
2. **Detecção de modo texto**: remover o teste de stdin vazio faz a busca do ani-cli travar esperando seleção de uma lista inexistente.
3. **`--multi` em toda tela**: habilitar multi no pós-play permite devolver `next` e `quit`, e o `case` do ani-cli cai em `quit` silencioso.
4. **Prompt como `$1`**: usar o primeiro argumento em vez do último troca o título por uma flag quando `ANI_CLI_MENU_FLAGS` está setado.
5. **Cores fixas fora do Ayaka**: contraste ruim e perda da integração com o kitty.

## Arquivos Relacionados

- `src/anibr-menu.sh` — [[Modulo UI Prototipo]]
- `bin/anibr` — [[Mapa de Arquivos]]
- `tests/contract.sh` — [[Plano de Testes]]
- `docs/06-Testes/Contrato do Menu.md` — [[Contrato do Menu]]
- `docs/02-Modulos/Modulo UI TUI.md` — [[Modulo UI TUI]]
