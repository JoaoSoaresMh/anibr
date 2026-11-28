# Plano: Interface Principal (AniBr)

## O que é

`anibr` sem argumentos abre uma home em tela cheia com o cabeçalho **AniBr**: busca, filtros, continuar assistindo, populares e gêneros. `anibr "título"` continua indo direto à busca.

## Para que serve

Centralizar descoberta e reduzir menus, mantendo o ani-cli como motor de episódios/reprodução e fallback.

## Onde está

- `docs/04-Mudancas/Plano da Interface Principal.md` (este plano)
- Futuro: `cmd/anibr-home`, `internal/miruro`, `internal/home`, `internal/player`, `internal/store`
- Decisões: ADRs a criar na implementação

## Do que depende

- [[Modulo Camada Miruro]] — `/search` com filtros/cursor e watch page
- [[Modulo Menu e Contrato de UI]] — TUI e protocolo atuais
- [[Modulo Generos]] — `?genres=`
- [[Modulo Player Wrapper]] — mpv e `extension_picky=0`
- [[ADR-002 Sem Fork e Atualizacao por Pacote]] — limite de manutenção

## Quem depende dele

- [[Plano de Implementacao]] — nova fase
- [[Mapa de Arquivos]] — arquivos futuros
- [[Plano de Testes]] — fixtures e e2e da home

---

## Como funciona

### 1. Decisões tomadas (28/11/2026)

- Nome/cabeçalho: **AniBr**.
- Mouse: teclado **+ mouse completo** (clique em itens/filtros, scroll).
- Alcance: **faseado**; home agora, cliente completo depois, ani-cli como fallback.
- Idioma: **escolher ao tocar**, com preferência PT-BR (1 requisição por título).
- Filtros da v1: **gênero, título, ordenação, idioma**.
- Home: **continuar assistindo, populares/em alta, explorar gêneros e Novos**.
- Novos: **temporada atual** pelo Miruro, ordenada por data do AniList (mais recente primeiro).
- `anibr "título"`: **direto à busca**; a home só abre sem argumentos.

### 2. Fluxo e layout

`anibr` → home → resultados → detalhe → episódios/idioma/qualidade → player.

Header “AniBr”; busca no topo; chips de filtro; abas Continuar/Populares/Novos/Gêneros; lista com painel de detalhes; rodapé de atalhos. Teclado: setas/`j k`, `/` busca, `Tab` foca filtros, `⏎` abre, `?` ajuda, `q` sai. Mouse: clique em chip/linha e scroll; regiões recalculadas no resize.

### 3. Dados e filtros

`/search` aceita `q`, `genres`, `yearFrom`, `yearTo`, `minScore`, `maxScore`, `format`, `status`, `season`, `country`, `sort` e `cursor`. `page=N` responde 400; paginação é por `nextCursor` (`hasMore`).

Ordenação: só o padrão (Mais Populares), `title` e `duration` são aceitos; valores como `score`/`newest` respondem 400. Para “Nota” e “Ano”, ordenar no cliente sobre os 24 itens carregados. Na aba Novos, `season`+`yearFrom/yearTo` filtram a temporada e o AniList fornece as datas; só os já lançados aparecem, em ordem decrescente. Gênero é single-select na v1.

### 4. Arquitetura

Opção **C (faseada)**: a home entrega descoberta e, ao escolher, chama o fluxo atual via `tea.ExecProcess` com `ANI_CLI_EXACT=1 -S 1 "<título exibido>"`; “Continuar” usa `-e <episódio>`. Se o cliente próprio falhar, o ani-cli assume.

Componentes: `internal/miruro` (HTTP, parser, fixtures), `internal/home` (Bubble Tea, busca/filtros/mouse), `internal/player` (mpv/idioma) e `internal/store` (histórico JSON + import do `ani-hsts`).

### 5. Idiomas

Decisão: o chip “Idioma” é uma **preferência de reprodução** (PT-BR > EN), não um filtro de catálogo. O detalhe busca o watch page e os masters HLS, lista áudio/legenda e aplica a escolha. Áudio PT só quando a fonte anuncia (Frieren sim; JJK/Naruto não); senão original japonês. Legenda PT > EN > desligada. Esconder títulos sem o idioma exigiria 24 watch pages e cache; fica fora da v1 (Fase C).

### 6. Fases

- **A — Home (concluída)**: busca título/gênero, ordenação, preferência de idioma, Continuar/Populares/Gêneros, mouse, hand-off; `anibr "x"` direto preservado.
- **B — Detalhe rico (concluída)**: episódios, áudio/legenda, player no app e fallback.
- **B.1 — Novos (concluída)**: temporada atual + datas do AniList, do mais recente ao mais antigo.
- **C — Escala**: histórico próprio/continuar completo, carga incremental por cursor, cache e capas opcionais no kitty.
- **D — Upstream**: `--json` ou fork mínimo se os dados do watch page não bastarem.

### 7. Entregue na Fase A

- [x] `cmd/anibr-home` + `bin/anibr-home`; `bin/anibr` sem argumentos abre a home (fallback para ani-cli).
- [x] `internal/miruro`: busca com `q`/`genres`/`cursor`, parser e fixtures HTML.
- [x] `internal/ui/home*`: Continuar/Populares/Novos/Gêneros, filtros, mouse e hand-off.
- [x] Histórico: lê `ani-hsts` para “Continuar”; resolvedor por título exato.
- [x] Testes: Go (parser/filtros/layout/mouse) e `tests/home_e2e.py` (teclado e mouse).

### Entregue na Fase B

- [x] Watch parser (`internal/miruro/watch.go`): episódios, streams, legendas.
- [x] Áudio a partir dos masters HLS; original + dublagens; padrão PT se existir.
- [x] Legendas PT/EN/etc. baixadas com o referer do ssub; ASS/VTT/SRT por conteúdo.
- [x] Player com `--alang`, legenda local, headers e wrapper `src/anibr-mpv`; fallback `f`.
- [x] Aba Novos com `internal/anilist`, filtro de temporada e ordem por lançamento.

Próximo: **Fase C** — histórico próprio, paginação por cursor e cache.

## O que pode quebrar se for alterado

1. **HTML do Miruro**: parser no Go duplica o shell; sem fixtures/testes, uma mudança no site quebra os dois.
2. **Filtro de idioma no catálogo**: 24 watch pages por busca podem gerar rate limit e home lenta.
3. **Mouse**: regiões clicáveis dependem do layout; resize/filtros precisam recalcular.
4. **Dois caminhos de reprodução**: cliente próprio e ani-cli podem divergir em headers/idioma/legenda.
5. **Histórico próprio**: migrar do `ani-hsts` sem perder IDs/progresso.
6. **Escopo**: começar pelo cliente completo multiplica o custo antes de validar a home.
7. **Novos**: depende do relógio local e do AniList; sem datas, a ordem cai para popularidade e o limite é a página de 24.

## Arquivos Relacionados

- `docs/00-Projeto.md` — [[00-Projeto]]
- `docs/04-Mudancas/Plano de Implementacao.md` — [[Plano de Implementacao]]
- `docs/02-Modulos/Modulo Generos.md` — [[Modulo Generos]]
- `docs/02-Modulos/Modulo Home.md` — [[Modulo Home]]
- `docs/05-Decisoes/ADR-008 Novos por temporada com AniList.md` — [[ADR-008 Novos por temporada com AniList]]
- `docs/06-Testes/Plano de Testes.md` — [[Plano de Testes]]
