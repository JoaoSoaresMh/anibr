# ADR-005: Busca por gênero sem fork

## Status

Aceita (Fase 1D).

## Contexto

O ani-cli 5.2 só pesquisa por título: `miruro_search` envia `q=` para `/search`. O Miruro, porém, aceita `?genres=Action` (e os 18 gêneros do AniList), devolvendo a mesma estrutura `items:[...]` com ID e título.

Injetar `&genres=` no `q` não funciona: o ani-cli usa `--data-urlencode`, que escaparia o `&`. Não há hook para passar uma lista de animes pronta; qualquer caminho passa por `miruro_search`.

## Decisão

Implementar o gênero na camada de UI:

1. `src/anibr-genres` consulta `/search?genres=<gênero>` e reusa o parser do `miruro_search`.
2. `bin/anibr --genre` mostra as listas na TUI e, ao escolher, chama o ani-cli com `ANI_CLI_EXACT=1 -S 1 "<título exibido>"`.
3. O match exato resolve o mesmo anime sem abrir o menu de animes; o resto do fluxo continua no pacote.

Validado com “A Silent Voice”, “Hunter x Hunter (2011)”, “Kaguya-sama: Love is War” e “One-Punch Man”, incluindo o seletor interativo de gênero.

## Consequências

### Positivas

- Gênero disponível sem fork, sem editar o pacote e sem duplicar o scraping de episódios/mídia.
- Reaproveita a TUI, o parser e o tratamento de Cloudflare.
- Funciona com `-e`, `-q`, `-d` e o player wrapper.
- Testável offline com `ANIBR_GENRES_SOURCE`.

### Negativas

- Depende do título exibido (inglês/romaji) e de um segundo `miruro_search`.
- Títulos duplicados podem resolver para outra entrada.
- Só a primeira página de 24 resultados; paginação é por cursor e não foi implementada.
- O modo gênero não combina com `-S`/`-c`.

### Trade-offs aceitos

- Re-fazer a busca por título em troca de zero fork.
- Lista de gêneros fixa em vez de raspar a UI de filtros (mais estável e suficiente).
- Interatividade via TUI em vez de `anibr --genre` retornar uma lista crua.

## Alternativas descartadas

1. **Fork/`--genre` upstream**: correto a longo prazo, mas exige rebase e pacote paralelo.
2. **AniList GraphQL**: daria metadados ricos, mas ainda falta o show ID do Miruro; o round-trip seria o mesmo.
3. **Passar o ID por histórico/arquivo**: `-c` também re-pesquisa por título; poluiria o histórico.
4. **Raspar o HTML da UI de filtros**: mais frágil que a URL `?genres=`.

## Arquivos Relacionados

- `src/anibr-genres` e `bin/anibr` — [[Modulo Generos]]
- `/usr/bin/ani-cli` (`miruro_search`, `ANI_CLI_EXACT`) — [[Modulo Camada Miruro]]
- `tests/genres.sh` — [[Plano de Testes]]
