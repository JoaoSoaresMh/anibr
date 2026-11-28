# Módulo: Home

## O que é

A home aberta por `anibr` sem argumentos: cabeçalho **AniBr**, busca, filtros, Continuar/Populares/Gêneros, mouse e hand-off para o ani-cli.

## Para que serve

Dar uma porta de entrada única e descobrível, sem decorar flags. `anibr "título"` continua indo direto à busca; a home cuida da navegação e dos filtros.

## Onde está

- `cmd/anibr-home/main.go` — entrada, fetcher e programa Bubble Tea
- `internal/miruro/` — cliente, `curl-impersonate`, parser de `/search` e watch page
- `internal/anilist/` — datas de lançamento para a aba Novos
- `internal/store/` — histórico (`ani-hsts`) e configuração (`config.json`)
- `internal/ui/home.go`, `home_layout.go`, `home_view.go` — modelo, hit-testing e render
- `internal/ui/detail.go`, `detail_view.go` — episódios, idiomas e player
- `tests/home_e2e.py`, `tests/detail_e2e.py`, `tests/fixtures/home-*.html` — e2e e fixtures
- `bin/anibr` — abre a home quando não há argumentos; fallback para ani-cli

## Do que depende

- [[Modulo Camada Miruro]] — busca, temporada e formato dos itens
- [[Modulo Detalhe]] — episódios, idiomas e player abertos pela home
- AniList GraphQL — datas de lançamento da aba Novos
- [[Modulo Generos]] — lista canônica de gêneros
- [[Modulo Player Wrapper]] — reprodução após o detalhe
- `curl-impersonate` e `miruro.cx`
- [[ADR-006 Home AniBr faseada]] e [[ADR-007 Idioma como preferencia no detalhe]]

## Quem depende dele

- [[Plano da Interface Principal]] — Fase A
- [[Plano de Implementacao]] — Fase 4
- [[Plano de Testes]] — unitários e e2e

---

## Como funciona

### 1. Entrada

`bin/anibr` sem argumentos executa `bin/anibr-home` (se existir) e exporta `ANIBR_ANI` para o hand-off. Com qualquer argumento (`anibr "x"`, `-c`, `-V`, `--genre`), o caminho antigo continua. Sem o binário da home, cai no ani-cli.

### 2. Tela

Abas **Continuar**, **Populares/Resultados**, **Novos** e **Gêneros**; busca no topo; chips de gênero, ordenação e idioma; lista + detalhe; rodapé. `Tab`/`1 2 3 4` trocam de aba, `/` foca a busca, `o` cicla a ordem, `l` o idioma, `?` mostra a ajuda.

### 3. Busca e filtros

A busca usa `q`; o gênero usa `genres`; o cursor vem de `nextCursor`. Ordenação (Populares, Título, Nota, Ano) é aplicada **no cliente** sobre os 24 itens, porque o servidor só aceita o padrão, `title` e `duration`. A digitação tem debounce de 280 ms e descarta respostas antigas por geração.

### 3b. Novos

A aba calcula a temporada pelo mês (`WINTER`/`SPRING`/`SUMMER`/`FALL` + ano), busca `/search?season=...&yearFrom=...&yearTo=...` e pede as datas ao AniList pelos IDs. Mostra só os já lançados, do mais recente para o mais antigo; sem AniList, mantém a ordem do Miruro e avisa. Limite: 24 itens da página. Ver [[ADR-008 Novos por temporada com AniList]].

### 4. Idioma

O chip é uma **preferência** (PT-BR > English), salva em `~/.config/anibr/config.json`. O detalhe aplica em áudio (se a fonte anunciar PT) e legenda; se não houver, usa japonês original + legenda PT ou inglês. Ver [[Modulo Detalhe]] e [[ADR-007 Idioma como preferencia no detalhe]].

### 5. Hand-off

Escolher um anime em Populares/Novos/Resultados abre o detalhe (Fase B). O hand-off antigo a `anibr -S 1 "<título>"` com `ANI_CLI_EXACT=1` continua em “Continuar” e no fallback `f` do detalhe. Se o título exato falhar, vale a limitação de duplicados do [[Modulo Generos]].

### 6. Mouse

`tea.WithMouseCellMotion`; o layout calcula regiões para busca, abas, chips e linhas. Clique seleciona; clique na linha já selecionada abre. Roda do mouse move o cursor. O detalhe tem o mesmo esquema para episódios/idiomas. O layout é recalculado a cada resize.

### 7. Dados e cache

`miruro.Client` usa `curl-impersonate` em produção e `ANIBR_HOME_SOURCE`/`ANIBR_HOME_WATCH_SOURCE` (fixtures) nos testes. O parser extrai ID, título (inglês → romaji), formato, status, episódios, nota, ano e descrição. A home carrega 24 itens por vez; paginação por cursor ainda não está na UI.

## O que pode quebrar se for alterado

1. **Parser do Miruro**: o HTML é JS-like; uma mudança de campo derruba títulos/metadados. Use as fixtures e rode `go test ./internal/miruro`.
2. **Hand-off por título**: `ANI_CLI_EXACT` depende do título exibido; títulos duplicados ou com `+` podem falhar.
3. **stdout da home**: a home não usa o contrato do menu; se ela imprimir algo no stdout, não quebra o ani-cli, mas polui o terminal após sair.
4. **Mouse**: as coordenadas vêm 0-based do Bubble Tea; mudar o layout sem atualizar `homeLayout` desalinha os cliques.
5. **Idioma**: o chip é preferência; o detalhe só aplica o que a fonte oferece. Prometer PT-BR em toda série quebra a expectativa (JJK/Naruto não têm áudio PT).
6. **Novos**: a temporada vem do relógio local; o AniList pode falhar e a ordem cai para popularidade. O limite de 24 é da página do Miruro.
7. **Histórico**: títulos antigos podem não casar no `ANI_CLI_EXACT`; o `ani-hsts` não guarda o ID do Miruro.

## Arquivos Relacionados

- `cmd/anibr-home/main.go` — [[Modulo Home]]
- `internal/ui/detail.go` — [[Modulo Detalhe]]
- `bin/anibr` — [[Mapa de Arquivos]]
- `docs/05-Decisoes/ADR-006 Home AniBr faseada.md` — [[ADR-006 Home AniBr faseada]]
- `docs/05-Decisoes/ADR-008 Novos por temporada com AniList.md` — [[ADR-008 Novos por temporada com AniList]]
- `tests/home_e2e.py` — [[Plano de Testes]]
