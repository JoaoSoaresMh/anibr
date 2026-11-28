# Módulo: Reproducao e Download

## O que é

As funções que transformam a escolha de qualidade em um comando de player: `select_quality`, `get_video_link`, `play_episode`, `play`, `download` e os casos específicos de player.

## Para que serve

Concentra as decisões de mídia — qual link tocar, com quais headers, legenda e áudio — e o loop de reprodução que mantém o menu pós-episódio ativo.

## Onde está

- `/usr/bin/ani-cli` linhas 267–282 (`select_quality`)
- `/usr/bin/ani-cli` linhas 284–295 (`get_video_link`)
- `/usr/bin/ani-cli` linhas 373–383 (`download`)
- `/usr/bin/ani-cli` linhas 385–392 (`android_mpv`)
- `/usr/bin/ani-cli` linhas 394–443 (`play_episode`)
- `/usr/bin/ani-cli` linhas 445–472 (`play`)
- Loop pós-play: linhas 686–707

## Do que depende

- [[Modulo Camada Miruro]] — `links`, `refr`, `origin`, `audio_link`, `sub_link`
- [[Modulo CLI e Configuracao]] — `player_function`, `quality`, `no_detach`
- [[Modulo Menu e Contrato de UI]] — menu de qualidade e pós-episódio
- [[Modulo Historico]] — `update_history` após tocar
- [[Modulo Player Wrapper]] — `src/anibr-mpv` corrige os segmentos HLS

## Quem depende dele

- [[Fluxo Reproducao]] — caminho principal
- [[Fluxo Download]] — `player_function=download`
- [[ADR-001 UI Externa via ANI_CLI_MENU]] — a UI não controla o player hoje
- [[Plano de Implementacao]] — Fase 2 (wrapper de player)

---

## Como funciona

### 1. Qualidade (`select_quality`, 267–282)

`best` pega a primeira linha; `worst` a última resolução válida; qualquer outro valor faz `grep -F`. Depois separa os campos por `|` em `refr`, `origin`, `hls`, `audio_link`, `sub_link` e extrai a URL após `>`.

### 2. Resolução do link (`get_video_link`, 284–295)

Chama `miruro_media <ep_no> <mode>`; se falhar, `die "No sources found for $mode!"`. Valida se o episódio existe em `ep_list` para distinguir "não lançado" de "sem fonte".

### 3. Player (`play_episode`, 394–443)

- Loga no syslog (se `logger` existir).
- `ani-skip` gera `--script-opts` quando `--skip`.
- Espera players anteriores (`wait`).
- Monta headers `Origin`, flags HLS, `--audio-file`, `--sub-file`, título.
- `case "$player_function"` cobre `debug`, `android_mpv`, `vlc`, `flatpak mpv`, `mpv`, `iina`, `syncplay`, `download`, `catt`, `iSH` e fallback genérico. O ramo é escolhido pelo **nome** do executável: o wrapper `src/anibr-mpv` cai em `*mpv*`, que passa headers e legenda.
- Com `no_detach=0` (default), mpv roda em background (`nohup ... &`); o menu pós-play aparece imediatamente com fzf e espera o player fechar com menus externos (`[ "$menu_program" != "fzf" ] && wait`, linha 442).
- `--dub`/`ANI_CLI_MODE=dub` troca para a trilha `dub`; o script não escolhe idioma — [[Modulo Camada Miruro]].
- O detalhe do app (Fase B) tem caminho próprio: watch parser, `--alang`/`--sub-file` e `src/anibr-mpv`; o ani-cli continua no hand-off e no fallback `f` — [[Modulo Detalhe]].

### 4. Loop pós-episódio (686–707)

`printf "next\nreplay\nprevious\nselect\nchange_quality\nquit" | nth "Playing episode ..."` em `while`. Cada ação altera `ep_no`/`video_link`/`quality` e repete `play`; `quit` cai no `*)` e chama `cleanup`.

### 5. Download (`download`, 373–383)

Baixa a legenda com `curl` em `.vtt`; tenta `yt-dlp` (com headers) e cai para `ffmpeg -c copy`. O nome do arquivo substitui caracteres inválidos por `_`.

## O que pode quebrar se for alterado

1. **Player em background sem controle**: `nohup ... &` desacopla o processo; sem `--no-detach` não há IPC nem como a UI saber se o vídeo terminou.
2. **Ordem dos campos de `links`**: `select_quality` lê 6 campos posicionais; qualquer mudança em `miruro_media` desalinha headers e legenda.
3. **`wait` bloqueante**: com menu customizado, `play_episode` espera o player fechar (linha 442) antes de mostrar o pós-play; um player que não fecha trava o loop.
4. **Download sem yt-dlp**: sem `yt-dlp`, HLS exige `-extension_picky 0`; remover essa flag quebra streams m3u8 no ffmpeg. Na reprodução, a flag vem do wrapper ([[Modulo Player Wrapper]]).
5. **Nome de arquivo**: `tr '<>:"/\\|?*' '_'` não trata espaços no início/fim nem nomes vazios.

## Arquivos Relacionados

- `/usr/bin/ani-cli` — [[Modulo Reproducao e Download]]
- `docs/03-Fluxos/Fluxo Reproducao.md` — [[Fluxo Reproducao]]
- `docs/03-Fluxos/Fluxo Download.md` — [[Fluxo Download]]
