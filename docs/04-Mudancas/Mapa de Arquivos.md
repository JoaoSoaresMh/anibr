# Mapa de Arquivos

## O que é

Inventário do que já existe na máquina, do que pertence a este repositório e do que será criado/alterado na implementação, com o local exato de cada mudança.

## Para que serve

Evitar edição de arquivos gerenciados pelo pacote e responder rapidamente "onde eu mexo para mudar X?".

## Onde está

- Sistema (somente leitura para nós): `/usr/bin/ani-cli`, `/usr/share/man/man1/ani-cli.1`
- Estado: `~/.local/state/ani-cli/ani-hsts`
- Config: `~/.config/fish/config.fish`
- Projeto: `~/Projetos/ani-cli-ui/`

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

| Caminho | Status | Papel |
|---|---|---|
| `docs/` | existente | este vault |
| `.upstream/ani-cli/` | existente (clone raso, ignorado no git) | fonte de consulta |
| `src/ani-menu.sh` | criado (1A) | menu fzf tematizado |
| `bin/ani` | criado (1A) | wrapper do ani-cli |
| `install.sh` | criado (1A) | symlinks em `~/.local/bin` |
| `tests/` | criado (1A) | fixtures, contrato, smoke, stubs |
| `.gitignore` | criado | ignora `.upstream/`, temporários |

Dependência de build: `go 1.27.1` (`/usr/sbin/go`, já instalado).
### 3. Arquivos planejados (Fase 1A — protótipo fzf)

| Caminho final | Ação | Papel | Depende de |
|---|---|---|---|
| `src/ani-menu.sh` | criado | protótipo do contrato em bash + fzf, tema Ayaka | [[Contrato do Menu]] |
| `bin/ani` | criado | wrapper: exporta `ANI_CLI_MENU` e chama `/usr/bin/ani-cli` | [[Modulo CLI e Configuracao]] |
| `~/.local/bin/ani` | criado | atalho no PATH | `bin/ani` |
| `~/.local/bin/ani-menu` | criado | descoberto pelo `command -v` do ani-cli | `src/ani-menu.sh` |
| `tests/fixtures/*` | criado | entradas reais de menu | [[Plano de Testes]] |
| `tests/contract.sh` | criado | valida protocolo | [[Contrato do Menu]] |

Estado em 28/11/2026: `ani` e `ani-menu` instalados em `~/.local/bin`; `ani -V` retorna 5.2.0.
### 3b. Arquivos planejados (Fase 1B — TUI Go)

| Caminho final | Ação | Papel |
|---|---|---|
| `go.mod` / `go.sum` | criar | módulo Go |
| `cmd/ani-menu/main.go` | criar | entrada do binário e leitura do protocolo |
| `internal/ui/model.go` | criar | estado Bubble Tea (lista, detalhes, busca, ajuda) |
| `internal/ui/theme.go` | criar | paleta Ayaka e estilos |
| `internal/menu/protocol.go` | criar | parse stdin/argv e saída de seleção |
| `bin/ani-menu` | gerar (`go build`) | binário final |
| `~/.local/bin/ani-menu` | symlink | troca do protótipo pelo binário |
### 4. Arquivos planejados (Fase 2, somente se aprovada)

| Caminho final | Ação | Papel |
|---|---|---|
| `src/ani-player` | criar | wrapper de mpv com IPC e OSD |
| `~/.config/ani-cli-ui/player.conf` | criar | flags e atalhos |
| `bin/ani` | editar | exportar `ANI_CLI_PLAYER` |
### 5. Arquivos de configuração do usuário (edições mínimas)

| Caminho | Ação | Motivo |
|---|---|---|
| `~/.config/fish/config.fish` | adicionar 2–3 linhas | `fish_add_path ~/.local/bin` (já existe) e alias opcional `ani` |
| `~/.local/share/applications/` | opcional | atalho de desktop, se a UI virar app |
### 6. Fase 3 (fork)

Se e somente se a UI precisar de dados que o menu não recebe (capa, sinopse, IDs), os arquivos passam a ser:

| Caminho | Ação |
|---|---|
| `.upstream/ani-cli` | virar fork com remote `upstream` |
| `packaging/PKGBUILD` | criar pacote `ani-cli-ui` |
| patch em `miruro_search`/`miruro_episodes` | adicionar saída JSON |

Decisão registrada em [[ADR-002 Sem Fork e Atualizacao por Pacote]].

## O que pode quebrar se for alterado

1. **Editar `/usr/bin/ani-cli`**: a próxima atualização do pacote sobrescreve ou gera conflito `.pacnew`; qualquer UI embutida some.
2. **Symlink errado em `~/.local/bin`**: se `ani` apontar para o script errado, `dep_ch "$menu_program"` falha e o ani-cli aborta antes da busca.
3. **`PATH` sem `~/.local/bin`**: o wrapper funciona, mas `command -v ani-menu` não encontra o menu e o script morre com "Program ... not found".
4. **Duas fontes de verdade de config**: flags no wrapper e em `ANI_CLI_MENU_FLAGS` divergentes fazem a UI se comportar diferente conforme o ponto de entrada.
5. **`.upstream/` versionado**: commits acidentais do clone poluem o repositório e dificultam o rebase da Fase 3.

## Arquivos Relacionados

- `/usr/bin/ani-cli` — [[Arquitetura do Ani-CLI]]
- `~/.config/fish/config.fish` — [[Modulo CLI e Configuracao]]
- `docs/04-Mudancas/Plano de Implementacao.md` — [[Plano de Implementacao]]
