# Fluxo: Reproducao

## O que é

A jornada do episódio escolhido até o vídeo tocar e o menu pós-episódio, incluindo continuar, pular, trocar qualidade e sair.

## Para que serve

Delimita o que a UI controla (menus) e o que hoje está fora do alcance dela (processo do player e teclas dentro do vídeo).

## Onde está

- `/usr/bin/ani-cli` linhas 267–295 (`select_quality`, `get_video_link`)
- `/usr/bin/ani-cli` linhas 394–443 (`play_episode`)
- `/usr/bin/ani-cli` linhas 445–472 (`play`)
- `/usr/bin/ani-cli` linhas 686–707 (loop pós-play)

## Do que depende

- [[Fluxo Busca e Selecao]] — entrega `ep_no` e `ep_list`
- [[Modulo Reproducao e Download]] — monta o comando do player
- [[Modulo Camada Miruro]] — resolve `video_link`
- [[Modulo Menu e Contrato de UI]] — menu de qualidade e pós-play
- [[Modulo Historico]] — grava o episódio

## Quem depende dele

- [[Plano de Implementacao]] — Fase 2 melhora esta etapa
- [[ADR-001 UI Externa via ANI_CLI_MENU]] — limite de escopo da Fase 1

---

## Diagrama de Sequencia

```mermaid
sequenceDiagram
  autonumber
  actor U as Usuário
  participant S as ani-cli
  participant W as miruro.cx
  participant P as mpv
  participant H as ani-hsts

  S->>W: GET /watch/<show>/x?ep=N
  W-->>S: tracks/providers/streams
  S->>S: miruro_media + miruro_m3u8
  S->>S: select_quality (best)
  S->>H: update_history(N)
  S->>P: mpv --referrer ... URL (nohup &)
  S->>U: menu pós-play (next/replay/...)
  U-->>S: quit
  S->>S: cleanup
```

## Detalhamento das Etapas

1. **Fontes**: `get_video_link` chama `miruro_media "$ep_no" "$mode"` e aborta se não houver fonte.
2. **Qualidade**: `select_quality` aplica `ANI_CLI_QUALITY` (`best` default) e separa headers/legenda/áudio.
3. **Comando do player**: `play_episode` monta `--referrer`, `Origin`, flags HLS, `--sub-file`, `--audio-file`, título e URL. O wrapper `src/anibr-mpv` entra como `player_function` e injeta `extension_picky=0` antes desses argumentos — ver [[Modulo Player Wrapper]].
   O detalhe do app (Fase B) tem um caminho próprio: escolhe o stream/idioma e chama `src/anibr-mpv` com `--alang`/`--sub-file` — ver [[Modulo Detalhe]].
4. **Detach**: por padrão `nohup ... &`; com `--no-detach` o player roda em primeiro plano e o script espera.
5. **Histórico**: `update_history` roda logo após disparar o player.
6. **Pós-play**: o loop usa `nth "Playing episode ..."`; `next/previous` navegam em `ep_list`, `select` reabre a lista, `change_quality` filtra `links`.
7. **Menu custom**: `[ "$menu_program" != "fzf" ] && wait` faz o pós-play só aparecer depois que o player fecha.

## O que pode quebrar se for alterado

1. **Player órfão**: remover o `wait` ou o `nohup` muda quem controla o ciclo de vida; a UI pode abrir o pós-play com vídeo ainda rodando.
2. **Qualidade inexistente**: `grep -F "$1"` sem match cai em "defaulting to best" no stderr e segue; a UI deve refletir o valor real usado.
3. **`next` no último episódio**: `sed -n '/^ep$/{n;p;}'` devolve vazio → `die "Out of range"`.
4. **Menu pós-play multilinha**: devolver mais de uma ação (ex.: `next` e `quit`) não casa no `case` e cai em `quit` silencioso.
5. **IPC ausente**: sem `--input-ipc-server`, a Fase 2 não consegue observar pausa/posição nem enviar comandos ao mpv.
6. **Segmentos com extensão falsa**: sem `extension_picky=0`, o mpv abre preto e sem áudio (`not in allowed_segment_extensions`). O wrapper cobre o caminho `anibr`; `ani-cli` direto continua sem a correção.

## Arquivos Relacionados

- `/usr/bin/ani-cli` — [[Fluxo Reproducao]]
- `docs/02-Modulos/Modulo Reproducao e Download.md` — [[Modulo Reproducao e Download]]
- `docs/05-Decisoes/ADR-001 UI Externa via ANI_CLI_MENU.md` — [[ADR-001 UI Externa via ANI_CLI_MENU]]
