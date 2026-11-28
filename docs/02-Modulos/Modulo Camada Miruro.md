# Módulo: Camada Miruro

## O que é

O conjunto de funções que conversa com `miruro.cx`: transporte HTTP, busca, lista de episódios, playlist m3u8 e tracks de áudio/legenda.

## Para que serve

Transformar HTML/JS bruto do site em listas simples que o resto do script consome. É a camada mais frágil do projeto: depende do formato interno do site e de proteção Cloudflare.

## Onde está

- `/usr/bin/ani-cli` linhas 152–178 (`miruro_curl`)
- `/usr/bin/ani-cli` linhas 180–188 (`miruro_search`)
- `/usr/bin/ani-cli` linhas 190–196 (`miruro_episodes`)
- `/usr/bin/ani-cli` linhas 198–209 (`miruro_m3u8`)
- `/usr/bin/ani-cli` linhas 211–265 (`miruro_media`)
- Constantes: linha 477 (`miruro_base`), 478 (`agent`), 487 (`curl_exe`)

## Do que depende

- `miruro.cx` (site, atrás de Cloudflare)
- `curl-impersonate` — [[Modulo CLI e Configuracao]]
- [[Modulo Menu e Contrato de UI]] — consome as listas
- [[Modulo Historico]] — re-resolve IDs via `miruro_search`

## Quem depende dele

- [[Fluxo Busca e Selecao]] — `miruro_search` e `miruro_episodes`
- [[Fluxo Reproducao]] — `miruro_media` e `miruro_m3u8`
- [[Fluxo Download]] — usa `video_link`, `audio_link` e `sub_link`
- [[Arquitetura do Ani-CLI]] — camada de dados

---

## Como funciona

### 1. Transporte (`miruro_curl`, 152–178)

Executa `$curl_exe -sL -A "$agent" --max-time 10`, anexa ` %{http_code}` ao final da resposta, separa status de corpo e trata três falhas: erro de rede, página "Just a moment" (Cloudflare) e HTTP != 2xx. A escolha do binário vem de `dep_ch_failover` (linha 487).

### 2. Busca (`miruro_search`, 180–188)

GET `miruro_base/search?q=<query>`, isola o array `items:[...]` e usa `sed` para extrair `id`, `external_ids` e `title`. Saída real (uma linha por anime):

```text
20:hDvb0oUMQRQgz9cJmhJULNQxNGU8ALkI:20<TAB>Naruto
1735:DUGBASzhpiMhAKoYon5sQMtd8DkPdk3-:1735<TAB>Naruto: Shippuden
```

O ID tem três partes: `anilist_id:provider_show_id:mal_id`. O histórico guarda só `al:<anilist_id>`.

### 3. Episódios (`miruro_episodes`, 190–196)

GET `miruro_base/watch/<show_id>/x?ep=1` e extrai todos os `number:`/`.number=`, ordenados numericamente. Saída: `1`, `2`, `3`…

Algumas entradas existem na busca mas não têm episódio nenhum no watch page (temporadas ainda não lançadas). Nesse caso a saída é vazia — ex.: `Sousou no Frieren 3rd Season` em 28/11/2026. O ani-cli trata isso como seleção inválida, não como "sem episódios".

### 4. Playlist (`miruro_m3u8`, 198–209)

Recebe o texto da playlist e a URL base, resolve URLs relativas, escolhe a faixa de áudio (`TYPE=AUDIO`, preferindo `DEFAULT=YES`) e monta `links` no formato `1080p >https://...`, ordenado por resolução.

### 5. Tracks (`miruro_media`, 211–265)

GET `watch/<show_id>/x?ep=<n>`, localiza `tracks:[...]`, filtra `ssub sub` ou `dub`, percorre provider → server → stream, e para HLS chama `miruro_m3u8`. Cada linha final tem sete campos separados por `|`:

```text
1080p server >url|referer|origin|hls|audio_url|sub_url
```

`select_quality` consome exatamente esse formato.

### 6. Faixas e idiomas

O watch page traz três trilhas: `dub` (áudio), `sub` e `ssub` (legendas). O Miruro expõe vários idiomas: em Jujutsu Kaisen, o dub tem inglês, português, espanhol, francês, alemão, italiano, russo e árabe; as legendas incluem português (Brasil, Crunchyroll). Naruto só trouxe inglês.

O ani-cli filtra legendas por inglês (`language:"en..."` ou label English) e **não** filtra o idioma do dub: `--dub`/`ANI_CLI_MODE=dub` coleta todos os provedores e o `best` escolhe por provedor/qualidade, sem informar o idioma. Em JJK ele selecionou `Vidstream-1` (provedor sem rótulo) com legenda inglesa, deixando o provedor `hop` (português) de fora. Não há opção de PT-BR hoje.

Consequência: o padrão é legenda em inglês; dublagem existe na fonte, mas a escolha de idioma exige patch/fork ou um resolvedor próprio.

## O que pode quebrar se for alterado

1. **403 Cloudflare**: usar `curl` puro ou UA diferente do `agent` da linha 478 derruba todas as funções em `miruro_curl`.
2. **Formato do ID**: mudar a ordem `anilist:show:mal` quebra `miruro_media` (`mal_id`, `_me_show`) e o `-c` do histórico.
3. **Regex do `items:[`**: qualquer mudança no HTML/JS do Miruro faz `miruro_search` retornar vazio e o script morrer em "No results found!".
4. **Separação por `|`**: adicionar um campo novo em `links` sem atualizar `select_quality` desalinha `refr`, `origin`, `hls`, `audio_link` e `sub_link`.
5. **`--max-time 10`**: redes lentas ou Cloudflare lento abortam a requisição antes da resposta; sintoma é "Connection error ... curl exit 28".
6. **Entrada sem episódios**: `miruro_episodes` vazio faz o `nth` devolver 1 e o script morrer em "Invalid episode selection" — mensagem enganosa, o anime não tem episódios no Miruro. Ex.: Frieren 3rd Season e Mahou Part 3.

## Arquivos Relacionados

- `/usr/bin/ani-cli` — [[Modulo Camada Miruro]]
- `.upstream/ani-cli/hacking.md` — método de reverse-engineering do upstream
- `docs/06-Testes/Plano de Testes.md` — testes de contrato das listas
