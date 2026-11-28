# ADR-008: Novos por temporada com datas do AniList

## Status

Aceita e implementada (aba Novos).

## Contexto

O Miruro aceita `season=WINTER|SPRING|SUMMER|FALL` com `yearFrom/yearTo`. Em 28/11/2026, `season=FALL&yearFrom=2026&yearTo=2026` devolveu 24 animes da temporada, mas **sem data de lançamento** e ordenados por popularidade.

O parâmetro `sort` do Miruro só aceitou o padrão, `title` e `duration`; valores como `score`/`newest` respondem 400. Os itens trazem `season_year` e `next_airing`, não o início da série.

O AniList GraphQL público devolve `startDate` por ID. Os itens do Miruro já incluem o `anilist` ID, então dá para casar sem uma segunda busca por título.

## Decisão

- Aba **Novos** com a temporada atual calculada pelo mês (WINTER/SPRING/SUMMER/FALL + ano).
- Busca no Miruro com `season` + `yearFrom`/`yearTo`.
- Datas de início via AniList (`id_in`, em lotes de 50), associadas pelo AniList ID.
- Mostrar apenas os **já lançados** (`startDate <= hoje`) e ordenar do mais recente para o mais antigo; empate por popularidade.
- Sem datas (AniList indisponível), manter a ordem do Miruro e avisar no rodapé.
- Limite atual: os 24 itens da página do Miruro; paginação fica para a Fase C.

## Consequências

### Positivas

- Ordem de lançamento real, sem depender do `sort` limitado do Miruro.
- Reaproveita os IDs que a home já recebe.
- Degradação suave: sem AniList, a aba ainda mostra a temporada.

### Negativas

- Uma requisição extra ao AniList ao abrir Novos.
- Só 24 títulos da temporada (página do Miruro).
- Animes com `startDate` nulo ficam no fim e não são filtrados por data.
- Futuros (ainda não lançados) não aparecem, por escolha de “lançados”.

## Alternativas descartadas

1. **Ordenar por popularidade**: não é “mais recente”.
2. **Usar `next_airing`**: é o próximo episódio, não o início da série.
3. **Buscar datas por título em outra fonte**: mais requisições e mais frágil.
4. **Usar `sort` do Miruro**: os valores de data retornam 400.

## Arquivos Relacionados

- `internal/anilist/client.go` — [[Modulo Home]]
- `internal/ui/home.go` — [[Modulo Home]]
- `docs/02-Modulos/Modulo Camada Miruro.md` — [[Modulo Camada Miruro]]
- `docs/06-Testes/Plano de Testes.md` — [[Plano de Testes]]
