# ADR-004: Segmentos HLS com extensão falsa

## Status

Aceita (correção 1C).

## Contexto

O episódio abria o mpv, mas a tela ficava preta e sem áudio. O diagnóstico:

- O m3u8 abre com HTTP 200 e lista segmentos `seg-N-...jpg`, `.html`, `.js`, `.css`, `.txt`, `.png`, `.webp`, `.ico`.
- Os arquivos são **MPEG-TS válidos** (`0x47` no início), apesar do `Content-Type: image/jpeg` e da extensão.
- O FFmpeg recusa: `... is not in allowed_segment_extensions`.
- O stream tem `h264 1056x800` + `aac 2ch 48000 Hz`; `ffprobe -extension_picky 0` lê normalmente.
- O upstream (5.2, `90238a8`) só usa `-extension_picky 0` no download, não no player.

## Decisão

Criar `src/anibr-mpv`, um wrapper que executa `mpv --demuxer-lavf-o=extension_picky=0 "$@"`, e exportá-lo em `bin/anibr` como `ANI_CLI_PLAYER` quando o usuário não escolheu outro player.

O nome contém `mpv` de propósito: o ani-cli seleciona o ramo do player por `*mpv*` e é esse ramo que repassa `--referrer`, `Origin`, legenda e título.

## Consequências

### Positivas

- Vídeo e áudio voltam sem fork e sem tocar no pacote.
- Download segue intocado (`-d` ignora o wrapper).
- Funciona para replay, próximo episódio e troca de qualidade.
- Testável com mpv falso (`tests/player.sh`) e com mpv real headless.

### Negativas

- Depende de mpv e do nome do arquivo conter `mpv`.
- Cada invocação ganha uma flag específica do FFmpeg; se o upstream corrigir, o wrapper fica redundante (inofensivo).
- Usuário que define `ANI_CLI_PLAYER` manualmente perde a correção.

### Trade-offs aceitos

- Preferir um wrapper explícito a um `mpv.conf` global, que afetaria todo o sistema.
- Preferir o wrapper a `ANI_CLI_PLAYER_FLAGS`, que vazaria para o ffmpeg no modo download.
- Não forkar nem esperar release: o problema é de reprodução e o workaround é local.

## Alternativas descartadas

1. **`~/.config/mpv/mpv.conf`**: resolveria, mas muda todo mpv do usuário e sai do escopo do projeto.
2. **`ANI_CLI_PLAYER_FLAGS`**: chega ao ffmpeg em `-d` e quebra o download.
3. **Fork/PR upstream**: correto a longo prazo, mas o upstream ainda não tem a correção; o wrapper resolve agora.
4. **Baixar com `-d` em vez de tocar**: funciona, mas não é reprodução.

## Arquivos Relacionados

- `src/anibr-mpv` — [[Modulo Player Wrapper]]
- `bin/anibr` — [[Mapa de Arquivos]]
- `/usr/bin/ani-cli` linhas 379–380 e 394–443 — [[Modulo Reproducao e Download]]
- `tests/player.sh` — [[Plano de Testes]]
