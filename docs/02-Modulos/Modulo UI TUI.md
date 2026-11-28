# Módulo: UI TUI

## O que é

A implementação principal da interface (Fase 1B): uma TUI em Go com Bubble Tea que cumpre o contrato `ANI_CLI_MENU`, com lista, painel de detalhes, busca incremental e paleta Ayaka.

## Para que serve

Substituir o protótipo fzf por uma UI própria, mantendo exatamente o mesmo protocolo. É o componente que o wrapper `bin/anibr` aponta por padrão quando o binário existe.

## Onde está

- `cmd/anibr-menu/main.go` — entrada, leitura do stdin, `/dev/tty`, filtro offline
- `internal/menu/protocol.go` — argumentos, telas, filtro, modo texto, emissão
- `internal/ui/model.go` — estado, teclas, layout e detalhes
- `internal/ui/theme.go` — paleta Ayaka e estilos
- `internal/menu/protocol_test.go`, `internal/ui/model_test.go` — testes
- `build.sh`, `install.sh`, `bin/anibr` — build e integração
- `bin/anibr-menu` — binário gerado (ignorado no git)

## Do que depende

- [[Contrato do Menu]] — protocolo que a TUI implementa
- [[Modulo CLI e Configuracao]] — `ANI_CLI_MENU`
- `bubbletea v1.3.10` e `lipgloss v1.1.0` (fixados em `go.mod`)
- Go 1.24+ (`go 1.24.0` no módulo; máquina tem 1.27.1)

## Quem depende dele

- [[Modulo UI Prototipo]] — serve de oráculo de paridade
- [[Plano de Implementacao]] — conclui a Fase 1
- [[Plano de Testes]] — mesmas fixtures mais testes Go e e2e

---

## Como funciona

### 1. Separação tty / stdout

O ani-cli manda os itens pelo **stdin** e lê a seleção no **stdout**. A TUI precisa de um terminal para desenhar. A solução:

1. `main` lê o stdin até o EOF quando ele **não** é um terminal.
2. Abre `/dev/tty` em `O_RDWR` para entrada e saída da TUI.
3. O stdout do processo fica reservado à seleção, impressa só depois do `tea.Quit`.

Sem isso, a TUI consumiria os itens como teclado ou sujaria o stdout com ANSI.

### 2. Camadas

| Pacote | Responsabilidade |
|---|---|
| `internal/menu` | interpretar argv, detectar tela, ler itens, filtrar, modo texto, emitir seleção |
| `internal/ui` | modelo Bubble Tea, teclas, layout, detalhes, ajuda |
| `cmd/anibr-menu` | cola: stdin → itens, `/dev/tty` → programa, stdout → resultado |

### 3. Telas e comportamento

O prompt define `Screen` (Busca, Gêneros, Animes, Episódios, Qualidade, Pós-episódio) e se há multi-seleção. O rodapé e o painel de detalhes mudam por tela; o topo mostra o nome da tela e a contagem. Prompts sintéticos do wrapper (`Select genre: `) também caem na TUI.

### 4. Filtro

`Matches` imita o modo estendido do fzf: termos separados por espaço são AND, `^`/`$` ancoram, `!` nega, tudo case-insensitive. `--filter` usa o mesmo motor e devolve os itens casados na ordem original, sem TUI (caminho dos testes).

### 5. Teclas

- Inicia com o campo de busca ativo: digitar filtra na hora.
- `↑↓`/`ctrl+p`/`ctrl+n` navegam; `⏎` escolhe.
- `esc` limpa a busca; com a busca vazia, entra no modo navegação.
- Navegação: `j/k`, `g/G`, `/` ou `i` volta à busca, `?` abre a ajuda, `q`/`esc` sai.
- `⇥` (busca) ou `espaço` (navegação) marca episódios; `⏎` emite todas as marcas na ordem original — o `nth` transforma a primeira e a última em intervalo.
- `ctrl+c` cancela em qualquer modo.

### 6. Modo texto

Stdin vazio + tela de busca: lê de `ANIBR_MENU_TEXT_SOURCE` (testes), senão `/dev/tty`, senão do stdin. Query vazia encerra com código 1.

### 7. Build e integração

`build.sh` compila com `-trimpath -ldflags '-s -w'`. `install.sh` builda e aponta `~/.local/bin/anibr-menu` para o binário; se o build falhar, usa o protótipo. `bin/anibr` prefere `bin/anibr-menu` e cai para `src/anibr-menu.sh`.

## O que pode quebrar se for alterado

1. **Escrever no stdout durante a TUI**: qualquer byte extra vira seleção e o ani-cli abre um episódio inválido.
2. **Ler a TUI do stdin**: com itens no stdin, as teclas nunca chegam; a tela congela. Use sempre `/dev/tty`.
3. **Habilitar multi fora de episódios**: o pós-play receberia duas ações e o `case` cairia em `quit`.
4. **Imprimir decoração na seleção**: `cut -d " " -f 1` no `nth` quebra com prefixos/ícones.
5. **Binário não buildado**: `bin/anibr-menu` é ignorado no git; clone novo precisa de `./install.sh` ou `./build.sh`, senão o wrapper usa o protótipo.
6. **Marcas fora de ordem**: emitir na ordem de clique produz range invertido no `sed`; a implementação ordena pela lista original.

## Arquivos Relacionados

- `internal/menu/protocol.go` — [[Contrato do Menu]]
- `internal/ui/model.go` — [[Modulo UI Prototipo]]
- `bin/anibr` — [[Mapa de Arquivos]]
- `tests/e2e.py` — [[Plano de Testes]]
- `docs/05-Decisoes/ADR-003 TUI em Go com UI no tty.md` — [[ADR-003 TUI em Go com UI no tty]]
