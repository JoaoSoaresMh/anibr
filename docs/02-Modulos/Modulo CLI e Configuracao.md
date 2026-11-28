# Módulo: CLI e Configuracao

## O que é

O bloco de entrada do script: lê variáveis de ambiente, interpreta argumentos, escolhe menu/player, valida dependências e decide a origem da lista (`search`, `history`, `nextep`).

## Para que serve

É o contrato de configuração do ani-cli. Toda UI, wrapper ou automação deve passar por aqui — e é onde `ANI_CLI_MENU` e `ANI_CLI_PLAYER` são definidos.

## Onde está

- `/usr/bin/ani-cli` linhas 475–610 (setup, parse, dependências)
- `/usr/bin/ani-cli` linhas 46–128 (`help_info`, `version_info`, `update_script`)
- `.upstream/ani-cli/README.md` (documentação pública das opções)
- `/usr/share/man/man1/ani-cli.1`

## Do que depende

- [[Modulo Menu e Contrato de UI]] — fornece `menu_program`
- [[Modulo Reproducao e Download]] — fornece `player_function`
- [[Modulo Camada Miruro]] — depende de `curl_exe` e `branch`
- [[Modulo Historico]] — usa `hist_dir`/`histfile`

## Quem depende dele

- [[Fluxo Busca e Selecao]] — recebe `query`, `index`, `exact_match`
- [[Fluxo Reproducao]] — recebe `quality`, `mode`, `player_extra_flags`
- [[Fluxo Download]] — recebe `download_dir`, `tmp_dir`
- [[Mapa de Arquivos]] — define onde o wrapper atua

---

## Como funciona

### 1. Variáveis de ambiente (linhas 480–521)

| Variável | Default | Efeito |
|---|---|---|
| `ANI_CLI_MODE` | `sub` | `sub` ou `dub` |
| `ANI_CLI_QUALITY` | `best` | `best`, `worst` ou resolução |
| `ANI_CLI_MENU` | `fzf` | programa de menu |
| `ANI_CLI_MENU_FLAGS` | vazio | flags extras repassadas ao menu |
| `ANI_CLI_PLAYER` | `mpv` | binário do player; usado como prefixo de caminho |
| `ANI_CLI_PLAYER_FLAGS` | vazio | flags extras do player |
| `ANI_CLI_NO_DETACH` | `0` | player em primeiro plano |
| `ANI_CLI_EXIT_AFTER_PLAY` | `0` | sai com o código do player |
| `ANI_CLI_SKIP_INTRO` | `0` | usa `ani-skip` |
| `ANI_CLI_EXACT` | `0` | exige título exato |
| `ANI_CLI_DOWNLOAD_DIR` / `_TMP_DIR` | `.` | destino do download |
| `ANI_CLI_LOG` | `1` | registra episódio no syslog |
| `ANI_CLI_HIST_DIR` | `~/.local/state/ani-cli` | estado |
| `ANI_CLI_DEFAULT_SOURCE` | `search` | `search`, `history`, `nextep` |
| `ANI_CLI_BRANCH` | `master` | branch do `-U` |

### 2. Argumentos (linhas 522–590)

Opções curtas e longas (`-q`, `-e/--range`, `-S`, `-c`, `-d`, `--dub`, `--rofi`, `--dmenu`, `--skip`, `--no-detach`, `--exit-after-play`, `-N`, `-U`). Qualquer token restante vira parte da query com `+` no lugar de espaço (linha 588).

### 3. Detecção de TTY (linhas 510–513)

Se `stdin` não for terminal, `menu_program` é **sobrescrito** para `dmenu` (se existir) ou `rofi` (se existir), antes de ler `--rofi`/`--dmenu`. Isso é crítico para a UI externa: ela só vale em execução interativa.

### 4. Checagem de dependências (linhas 596–609)

`dep_ch` valida `sed`, `grep`, o menu e o player; `dep_ch_failover` escolhe `curl_firefox135,curl_chrome136,curl_chrome116,curl_ff117,curl`.

### 5. Help, versão e update (46–128)

`version_number` é literal na linha 3 (`5.2.0`). `update_script` baixa o script do GitHub e aplica `patch` em `$0` — funciona só se o arquivo for gravável pelo usuário.

## O que pode quebrar se for alterado

1. **UI sumindo**: wrapper que redireciona stdin (`< /dev/null`, pipe) faz o script trocar `ANI_CLI_MENU` por `dmenu`/`rofi`.
2. **Qualidade ignorada**: `ANI_CLI_QUALITY` só é aplicada em `select_quality`; valores como `1080p` precisam existir em `links`.
3. **Update corrompendo o pacote**: `-U` faz `patch "$0"`; em `/usr/bin/ani-cli` o resultado sai do controle do pacman.
4. **Player não encontrado**: `ANI_CLI_PLAYER` é comparado por padrão de string (`*mpv*`, `*vlc*`); caminhos exóticos caem no `case` genérico.
5. **Query mutilada**: o `sed` da linha 588 troca espaços por `+`; caracteres especiais precisam de encoding em `miruro_curl`.

## Arquivos Relacionados

- `/usr/bin/ani-cli` — [[Modulo CLI e Configuracao]]
- `.upstream/ani-cli/README.md` — opções e exemplos
- `docs/04-Mudancas/Mapa de Arquivos.md` — wrapper planejado
