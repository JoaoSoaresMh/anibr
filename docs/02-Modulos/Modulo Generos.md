# Módulo: Generos

## O que é

A busca por gênero do wrapper: `src/anibr-genres` consulta o filtro `?genres=` do Miruro e `bin/anibr --genre` encadeia a escolha com a TUI e o ani-cli.

## Para que serve

Explorar animes por gênero sem depender do título. O ani-cli 5.2 só pesquisa por `q=`, então a funcionalidade vive na camada de UI, sem fork.

## Onde está

- `src/anibr-genres` — lista canônica, fetch e parser
- `bin/anibr` — opções `-g`/`--genre [gênero]` e `--genre=`
- `tests/genres.sh`, `tests/genre_e2e.py`, `tests/fixtures/genres.html`
- `tests/bin/ani-cli-stub`, `tests/bin/menu-none` — costuras de teste

## Do que depende

- `miruro.cx` e `curl-impersonate` — [[Modulo Camada Miruro]]
- [[Modulo Menu e Contrato de UI]] — TUI usada como seletor (tela Gêneros)
- [[Modulo Player Wrapper]] — reprodução depois da escolha
- `ANI_CLI_EXACT=1` e `-S 1` do ani-cli

## Quem depende dele

- [[Fluxo Busca e Selecao]] — entrada alternativa ao título
- [[Plano de Implementacao]] — Fase 1D
- [[Plano de Testes]] — suíte offline

---

## Como funciona

### 1. Lista de gêneros

`src/anibr-genres list` imprime os 18 gêneros do AniList usados pelo Miruro: Action, Adventure, Comedy, Drama, Ecchi, Fantasy, Horror, Mahou Shoujo, Mecha, Music, Mystery, Psychological, Romance, Sci-Fi, Slice of Life, Sports, Supernatural e Thriller. A busca aceita maiúsculas/minúsculas e canonicaliza o nome.

### 2. Fetch

`src/anibr-genres search <gênero>` faz `GET https://miruro.cx/search?genres=<gênero>` com o mesmo `agent` e `curl-impersonate` do ani-cli. Detecta Cloudflare (`Just a moment`) e resposta vazia. Para testes, `ANIBR_GENRES_SOURCE=<arquivo>` lê o HTML local em vez da rede.

### 3. Parser

Reutiliza o pipeline do `miruro_search`: isola `items:[...]`, extrai `id`, `external_ids` e `title`, e imprime `anilist:show:mal<TAB>título`. Prefere `english` e cai para `romaji`, exatamente como o ani-cli.

### 4. Fluxo no wrapper

1. `-g`/`--genre` sem valor abre o seletor “Select genre: ” na TUI.
2. Com valor (`--genre Sci-Fi`), pula o seletor.
3. A lista de animes é exibida como `N título` em “Select anime: ”.
4. O título escolhido é passado ao ani-cli com `ANI_CLI_EXACT=1 -S 1 <título>`.
5. O match exato dispensa o menu de animes; episódios, qualidade e pós-play seguem normais.

`-S` e `-c` são recusados no modo gênero (a seleção vem do gênero). `-e`, `-q`, `-d` e os demais flags são repassados.

### 5. Evidência

- Sem rede: `tests/genres.sh` cobre lista, parser, normalização, encadeamento, cancelamento e conflito de flags.
- Com rede: `anibr --genre Sci-Fi` e `anibr --genre` (seletor) chegaram ao player com “One-Punch Man Episode 1”; títulos com pontuação (A Silent Voice, Hunter x Hunter, Kaguya-sama) também resolveram. Reproduzível com `tests/genre_e2e.py [--picker] Sci-Fi`.

## O que pode quebrar se for alterado

1. **Parser divergente**: se o HTML do Miruro mudar e só um dos parsers for atualizado, gênero e título passam a devolver formatos diferentes.
2. **Remover `ANI_CLI_EXACT`**: o ani-cli abre o menu de animes de novo ou escolhe outro resultado.
3. **Passar romaji**: o match exato compara com o título exibido (inglês quando existe); romaji falha.
4. **`+` no título**: o ani-cli troca `+` por espaço na query exata; títulos com `+` podem não casar.
5. **Título duplicado**: duas entradas com o mesmo nome podem resolver para a primeira; o ID escolhido no gênero é perdido.
6. **Paginação**: só a primeira página (24 itens) é usada; `?page=N` responde 400 e o cursor não é implementado.

## Arquivos Relacionados

- `src/anibr-genres` — [[Modulo Generos]]
- `bin/anibr` — [[Mapa de Arquivos]]
- `docs/05-Decisoes/ADR-005 Busca por genero sem fork.md` — [[ADR-005 Busca por genero sem fork]]
- `tests/genres.sh` — [[Plano de Testes]]
