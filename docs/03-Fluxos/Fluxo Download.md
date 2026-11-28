# Fluxo: Download

## O que é

O caminho alternativo ativado por `-d`: em vez de tocar, baixa vídeo (e legenda) para `ANI_CLI_DOWNLOAD_DIR`.

## Para que serve

Documentar as dependências opcionais e os pontos onde a UI pode exibir progresso — hoje o ffmpeg escreve direto no terminal.

## Onde está

- `/usr/bin/ani-cli` linhas 373–383 (`download`)
- `/usr/bin/ani-cli` linha 604 (checagem de `yt-dlp`/`ffmpeg`)
- `/usr/bin/ani-cli` linha 441 (`download` dentro do `case` do player)

## Do que depende

- [[Modulo Reproducao e Download]] — `player_function=download`
- [[Modulo Camada Miruro]] — `video_link`, `audio_link`, `sub_link`
- [[Modulo CLI e Configuracao]] — `download_dir`, `tmp_dir`
- `yt-dlp` (opcional) e `ffmpeg`

## Quem depende dele

- [[Modulo CLI e Configuracao]] — validação de dependências na linha 604
- [[Plano de Implementacao]] — Fase 3 (UI de progresso) se desejado
- [[Fluxo Reproducao]] — compartilha `select_quality`

---

## Diagrama de Sequencia

```mermaid
sequenceDiagram
  autonumber
  actor U as Usuário
  participant S as ani-cli
  participant W as miruro.cx
  participant Y as yt-dlp
  participant F as ffmpeg

  U->>S: ani-cli -d -e 1 "naruto"
  S->>W: resolve fontes (igual ao play)
  S->>W: GET sub_link (.vtt)
  alt yt-dlp disponível e sem áudio separado
    S->>Y: yt-dlp --referer ... URL
  else
    S->>F: ffmpeg -c copy (HLS/áudio/legenda)
  end
  S-->>U: arquivo em ANI_CLI_DOWNLOAD_DIR
```

## Detalhamento das Etapas

1. **Seleção**: `-d` troca `player_function` para `download`; o resto do fluxo de busca/reprodução é idêntico.
2. **Legenda**: `curl -fsSL ... "$sub_link" -o "<nome>.vtt"` roda antes do vídeo.
3. **Nome**: `<titulo> Episode <n>` com `<>:"/\|?*` trocados por `_`.
4. **yt-dlp**: usado quando não há `audio_link` (ou ffmpeg ausente); `-N 16`, retries infinitos, `-P` para destino e temp.
5. **ffmpeg**: fallback com `-c copy`, segundo input para áudio, `-extension_picky 0` em HLS.
6. **Saída**: `exit 0` logo após o download (linha 673), sem menu pós-play.

## O que pode quebrar se for alterado

1. **Legenda sem URL**: remover a checagem de `sub_link` tenta baixar vazio e cria `.vtt` corrompido.
2. **Nome vazio**: títulos compostos só por caracteres inválidos geram `.mp4` sem nome.
3. **yt-dlp sem headers**: sem `--referer`/`Origin`, o CDN responde 403 e o fallback ffmpeg assume.
4. **Áudio separado**: se `yt-dlp` for usado com `audio_link`, o vídeo baixa sem a faixa de áudio.
5. **Disco cheio**: não há checagem de espaço; o ffmpeg falha com exit code não tratado.

## Arquivos Relacionados

- `/usr/bin/ani-cli` — [[Fluxo Download]]
- `docs/02-Modulos/Modulo Reproducao e Download.md` — [[Modulo Reproducao e Download]]
- `docs/06-Testes/Plano de Testes.md` — teste de download com player falso
