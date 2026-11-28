# Módulo: Player Wrapper

## O que é

`src/anibr-mpv`: um wrapper mínimo do mpv que injeta `--demuxer-lavf-o=extension_picky=0` e repassa todos os argumentos montados pelo ani-cli.

## Para que serve

Fazer o mpv reproduzir os segmentos HLS do Miruro, que chegam com extensões falsas (`.jpg`, `.html`, `.js`…), sem editar `/usr/bin/ani-cli` e sem afetar o download. É a Fase 2 mínima, ainda sem IPC/OSD.

## Onde está

- `src/anibr-mpv` — wrapper
- `bin/anibr` — exporta `ANI_CLI_PLAYER` quando o usuário não definiu
- `tests/player.sh` — teste do wrapper e da exportação
- `docs/05-Decisoes/ADR-004 Segmentos HLS com extensao falsa.md` — decisão

## Do que depende

- [[Modulo Reproducao e Download]] — monta a linha do player
- [[Modulo Camada Miruro]] — playlist e segmentos
- mpv com FFmpeg ≥ 7 (opção `extension_picky`)

## Quem depende dele

- [[Fluxo Reproducao]] — caminho principal de vídeo
- [[Plano de Implementacao]] — correção 1C
- [[Plano de Testes]] — `tests/player.sh`

---

## Como funciona

### 1. Ativação

`bin/anibr` só exporta `ANI_CLI_PLAYER="$root/src/anibr-mpv"` quando **as duas** condições valem: `ANI_CLI_PLAYER` está vazio e `mpv` existe no PATH. Assim o usuário mantém o direito de escolher VLC/outro player.

### 2. Seleção do ramo pelo nome

O ani-cli escolhe o comando pelo `case "$player_function"` e usa `*mpv*` para o ramo que passa `--referrer`, `Origin`, `--sub-file` e `--force-media-title`. Por isso o arquivo **precisa** ter `mpv` no nome. Sem isso, o ramo genérico perde os headers e o CDN responde 403.

### 3. Flag injetada

```bash
exec mpv --demuxer-lavf-o=extension_picky=0 "$@"
```

`extension_picky` é opção do demuxer HLS do FFmpeg. Desligá-la permite segmentos com extensão fora da lista, sem mudar o conteúdo (que é MPEG-TS de verdade).

### 4. Download continua separado

Com `-d`, o ani-cli define `player_function=download` e ignora `ANI_CLI_PLAYER`. O download já aplica `-extension_picky 0` no próprio ffmpeg; não passamos `ANI_CLI_PLAYER_FLAGS` justamente para não injetar flag de mpv no ffmpeg.

### 5. Celluloid opcional

`src/anibr-celluloid` traduz as opções do detalhe (`--referrer`, headers, `--sub-file`, `--alang`, título) para `--mpv-*` e mantém `extension_picky=0`. Aponte `ANIBR_MPV` para ele para usar no detalhe; o fallback do ani-cli continua no `src/anibr-mpv`.

### 6. Evidência

- `ffprobe` com a flag lista `h264 1056x800` e `aac 2ch 48000 Hz`.
- mpv real decodificou 120 quadros com a URL do Miruro, sem erro, e recebeu `extension_picky`, `referrer`, `Origin` e legenda.
- Sem a flag: `not in allowed_segment_extensions` e tela preta.

## O que pode quebrar se for alterado

1. **Renomear sem `mpv`**: cai no ramo genérico, perde headers e volta o HTTP 403.
2. **Usar `ANI_CLI_PLAYER_FLAGS`**: a variável também chega ao ffmpeg no `-d` e quebra o download.
3. **Remover a flag**: volta o erro de extensão e o vídeo não abre.
4. **Definir `ANI_CLI_PLAYER`**: o wrapper é ignorado e o problema volta para aquele player (comportamento esperado).
5. **Mp4 sem `mpv` instalado**: `bin/anibr` não exporta nada; o ani-cli escolhe outro player ou falha como antes.

## Arquivos Relacionados

- `src/anibr-mpv` — [[Modulo Player Wrapper]]
- `bin/anibr` — [[Mapa de Arquivos]]
- `tests/player.sh` — [[Plano de Testes]]
- `docs/05-Decisoes/ADR-004 Segmentos HLS com extensao falsa.md` — [[ADR-004 Segmentos HLS com extensao falsa]]
