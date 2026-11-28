# Mapa de Arquivos

## O que é

Inventário do que já existe na máquina, do que pertence a este repositório e do que será criado/alterado na implementação, com o local exato de cada mudança.

## Para que serve

Evitar edição de arquivos gerenciados pelo pacote e responder rapidamente "onde eu mexo para mudar X?".

## Onde está

- Sistema (somente leitura para nós): `/usr/bin/ani-cli`, `/usr/share/man/man1/ani-cli.1`
- Estado: `~/.local/state/ani-cli/ani-hsts`
- Config: `~/.config/fish/config.fish`
- Projeto: `~/Projetos/anibr/`

## Do que depende

- [[Arquitetura do Ani-CLI]]
- [[Modulo CLI e Configuracao]]
- [[Perguntas de Interface]] — define nomes/tema dos arquivos da UI

## Quem depende dele

- [[Plano de Implementacao]]
- [[ADR-002 Sem Fork e Atualizacao por Pacote]]
- [[Contrato do Menu]]

---

## Como funciona

### 1. Arquivos do sistema (nunca editar)

| Caminho | Origem | Papel |
|---|---|---|
| `/usr/bin/ani-cli` | pacote AUR `ani-cli 5.2-1` | script completo |
| `/usr/share/man/man1/ani-cli.1` | pacote AUR | manual |
| `/var/lib/pacman/local/ani-cli-*` | pacman | metadados do pacote |
| `~/.local/state/ani-cli/ani-hsts` | runtime | histórico TSV |

### 2. Repositório do projeto

| Caminho | Fase | Papel |
|---|---|---|
| `docs/` | — | este vault |
| `.upstream/ani-cli/` | — | clone raso, ignorado no git |
| `go.mod` / `go.sum` | 1B | módulo e dependências fixadas |
| `cmd/anibr-menu/main.go` | 1B | entrada: stdin → itens, `/dev/tty` → TUI, stdout → seleção |
| `internal/menu/` | 1B | protocolo, telas, filtro, modo texto |
| `internal/ui/` | 1B | modelo Bubble Tea, tema Ayaka, layout e testes |
| `src/anibr-menu.sh` | 1A | protótipo fzf, fallback e oráculo de paridade |
| `src/anibr-mpv` | 1C | wrapper do mpv que injeta `extension_picky=0` |
| `src/anibr-genres` | 1D | lista de gêneros, fetch `?genres=` e parser |
| `bin/anibr` | 1A | wrapper; menu Go, player wrapper, modo gênero e fallback fzf |
| `bin/anibr-menu` | 1B | binário gerado, **ignorado no git** |
| `build.sh` | 1B | compila o binário |
| `install.sh` | 1A | build + symlinks em `~/.local/bin` |
| `tests/` | 1A/1B/1C/1D | fixtures, contrato, smoke, player, gêneros, home, novos, detalhe, e2e e stubs |
| `tests/genres.sh` | 1D | parser offline; `genre_e2e.py` valida o fluxo por pty |
| `.gitignore` | — | ignora `.upstream/`, `bin/anibr-menu`, temporários |
| `~/.local/bin/anibr` | 1A | symlink para `bin/anibr` |
| `~/.local/bin/anibr-menu` | 1B | symlink para o binário Go |

### 2b. Home + Detalhe (Fases A/B concluídas)

| Caminho | Ação | Papel |
|---|---|---|
| `cmd/anibr-home/main.go` | criado | entrada; home e hand-off |
| `internal/miruro/` + `internal/anilist/` + `internal/home/` + `internal/store/` | criado | busca/watch, datas, TUI, histórico/config |
| `internal/ui/detail*` | criado | episódios, idiomas e player — [[Modulo Detalhe]] |
| `bin/anibr-home` | gerado | binário (ignorado no git) |

Dependência de build: `go 1.24+` (máquina tem 1.27.1), Bubble Tea `v1.3.10`, Lip Gloss `v1.1.0`.

Estado em 28/11/2026: symlinks ativos, `anibr -V` = 5.2.0, `pacman -Qkk ani-cli` limpo. Sem Go, `install.sh` cai para `src/anibr-menu.sh`. `src/anibr-mpv` não tem symlink: o `bin/anibr` o referencia pelo caminho absoluto.

### 3. Arquivos planejados (Fase 2, somente se aprovada)

| Caminho final | Ação | Papel |
|---|---|---|
| `src/ani-player` | criar | wrapper de mpv com IPC e OSD |
| `~/.config/anibr/player.conf` | criar | flags e atalhos |
| `bin/anibr` | editar | exportar `ANI_CLI_PLAYER` |

### 4. Arquivos de configuração do usuário (edições mínimas)

| Caminho | Ação | Motivo |
|---|---|---|
| `~/.config/fish/config.fish` | adicionar 2–3 linhas | `fish_add_path ~/.local/bin` (já existe) e alias opcional `anibr` |
| `~/.local/share/applications/` | opcional | atalho de desktop, se a UI virar app |

### 5. Fase 3 (fork)

Se e somente se a UI precisar de dados que o menu não recebe (capa, sinopse, IDs), os arquivos passam a ser:

| Caminho | Ação |
|---|---|
| `.upstream/ani-cli` | virar fork com remote `upstream` |
| `packaging/PKGBUILD` | criar pacote `anibr` |
| patch em `miruro_search`/`miruro_episodes` | adicionar saída JSON |

Decisão registrada em [[ADR-002 Sem Fork e Atualizacao por Pacote]].

## O que pode quebrar se for alterado

1. **Editar `/usr/bin/ani-cli`**: a próxima atualização do pacote sobrescreve ou gera conflito `.pacnew`; qualquer UI embutida some.
2. **Symlink errado em `~/.local/bin`**: se `anibr` apontar para o script errado, `dep_ch "$menu_program"` falha e o ani-cli aborta antes da busca.
3. **`PATH` sem `~/.local/bin`**: o wrapper funciona, mas `command -v anibr-menu` não encontra o menu e o script morre com "Program ... not found".
4. **Duas fontes de verdade de config**: flags no wrapper e em `ANI_CLI_MENU_FLAGS` divergentes fazem a UI se comportar diferente conforme o ponto de entrada.
5. **`.upstream/` versionado**: commits acidentais do clone poluem o repositório e dificultam o rebase da Fase 3.

## Arquivos Relacionados

- `/usr/bin/ani-cli` — [[Arquitetura do Ani-CLI]]
- `~/.config/fish/config.fish` — [[Modulo CLI e Configuracao]]
- `docs/04-Mudancas/Plano de Implementacao.md` — [[Plano de Implementacao]]
