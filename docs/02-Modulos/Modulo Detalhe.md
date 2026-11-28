# Módulo: Detalhe

## O que é

A tela aberta ao escolher um anime na home: episódios, idiomas de áudio/legenda, reprodução no app e fallback para o ani-cli.

## Para que serve

Tirar do ani-cli a escolha de idioma e dar uma reprodução previsível em PT-BR quando a fonte oferece. É a Fase B do [[Plano da Interface Principal]].

## Onde está

- `internal/miruro/watch.go` — parser do watch page, streams, áudio e legendas
- `internal/ui/detail.go` — modelo, escolhas e player
- `internal/ui/detail_view.go` — layout, mouse e render
- `tests/detail_e2e.py`, `tests/fixtures/watch.html`, `tests/fixtures/master.m3u8`
- `tests/bin/mpv-stub` — player falso
- `src/anibr-mpv` — wrapper real (extension_picky)

## Do que depende

- [[Modulo Camada Miruro]] — watch page, providers e masters HLS
- [[Modulo Home]] — abre o detalhe ao escolher um anime
- [[Modulo Player Wrapper]] — `src/anibr-mpv`
- [[ADR-007 Idioma como preferencia no detalhe]]
- `curl-impersonate`

## Quem depende dele

- [[Plano da Interface Principal]] — Fase B
- [[Plano de Implementacao]] — Fase 4
- [[Plano de Testes]] — e2e do detalhe

---

## Como funciona

### 1. Watch page

`client.Watch` baixa `watch/<show>/x?ep=N` e extrai:

- episódios (`number:` / `.number=`), ordenados e sem duplicatas;
- streams de `sub`/`ssub` (áudio original) e `dub` (dublagem), com provider, server, headers e URL;
- legendas dos arrays `subtitles:[`, com idioma, label, arquivo, formato e o referer do **provedor do ssub**.

O parser é tolerante: provedores sem streams diretos (embed) são ignorados.

### 2. Idiomas de áudio

Os labels da página são de **legenda**, não de áudio. O idioma real vem do master HLS de cada provedor (`#EXT-X-MEDIA:TYPE=AUDIO,LANGUAGE=...`). `DiscoverAudio` consulta um master por provedor, em paralelo, e monta as opções.

O detalhe sempre inclui **Japonês (original)**. Se o master não anuncia idiomas, surge uma opção “Dublado (provedor)”. O padrão é: **PT-BR se existir; senão original**.

### 3. Legendas

As opções são agrupadas por idioma (PT, EN, ES, FR, DE, IT, JA…) e a melhor variante é escolhida (Brasil/Crunchyroll/default). O padrão é **PT-BR; senão inglês; senão desligada**.

A legenda é baixada com o **referer do provedor do ssub** (não do áudio) para um arquivo temporário. A extensão é detectada pelo conteúdo (ASS, VTT ou SRT), porque o Miruro serve ASS com extensão `.jpeg`. O arquivo é removido quando o player fecha.

### 4. Reprodução

`BuildPlay` escolhe o stream:

- áudio original → primeiro stream de `sub`/`ssub`;
- dublado → stream do mesmo provider/server da opção; fallback para qualquer dub.

O player recebe `--referrer`, `Origin`, `--sub-file` (arquivo local), `--alang=<código>` para dublagem e `--force-media-title`. O wrapper `src/anibr-mpv` adiciona `extension_picky=0`.

### 5. Tela e teclado

Episódios à esquerda; áudio e legenda à direita; “⏎ tocar”. `↑↓/jk` episódio, `a` áudio, `s` legenda, `⏎` tocar, `f` abrir no ani-cli, `esc` voltar. Mouse: clique no episódio/opção; clique de novo no episódio selecionado toca.

### 6. Fallback

Se o watch page ou os streams falharem, a tela mostra o erro e `f` abre o fluxo antigo com `ANI_CLI_EXACT=1 -S 1 <título>`. A home também mantém o hand-off para “Continuar”.

### 7. Disponibilidade real

- **Frieren**: áudio PT, EN, ES, FR, DE, IT, JA etc.; legenda PT (Brasil, Crunchyroll, ASS). Validado com mpv real.
- **JJK/Naruto**: áudio japonês/inglês (e alemão no JJK); **sem áudio PT** encontrado; legendas PT existem.
- Ou seja: PT-BR é preferência, não garantia. A tela mostra apenas o que a fonte oferece.

## O que pode quebrar se for alterado

1. **Labels como áudio**: usar `label` da página para áudio escolhe o idioma errado; o áudio vem do master.
2. **Headers da legenda**: baixar o ssub com o referer do áudio dá 403; use o provedor da legenda.
3. **Extensão da legenda**: salvar ASS como `.vtt` faz o mpv falhar; detecte pelo conteúdo.
4. **Temp files**: não remover o arquivo após o player deixa lixo em `/tmp`.
5. **Provider ausente no episódio**: cair para qualquer dub pode trocar o idioma; avise/ajuste o `--alang`.
6. **Watch page mudou**: parser e fixtures precisam ser atualizados; o fallback `f` mantém o usuário funcionando.

## Arquivos Relacionados

- `internal/miruro/watch.go` — [[Modulo Camada Miruro]]
- `internal/ui/detail.go` — [[Modulo Home]]
- `docs/05-Decisoes/ADR-007 Idioma como preferencia no detalhe.md` — [[ADR-007 Idioma como preferencia no detalhe]]
- `tests/detail_e2e.py` — [[Plano de Testes]]
