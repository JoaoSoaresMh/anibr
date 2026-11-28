# Plano: Interface Principal (Ancci)

## O que é

Visão de produto para `ani` **sem argumentos** abrir uma home em tela cheia — nome provisório “Ancci” — com busca e filtros, em vez de cair direto no prompt do ani-cli.

## Para que serve

Centralizar descoberta, filtros, histórico e reprodução numa única TUI, reduzindo menus e mantendo o ani-cli como fonte de dados e fallback.

## Onde está

- `docs/04-Mudancas/Plano da Interface Principal.md` (este rascunho)
- Futuro: `cmd/ancci`, `internal/home`, `internal/miruro`, `internal/player`, `internal/store`
- Decisões que sairão daqui: ADRs novas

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

### 1. Fluxo proposto

`ani` → home (busca, filtros, continuar, populares) → resultados → detalhes → episódios/língua/qualidade → player. `ani "título"` continua indo direto para a busca. Teclado + mouse (a confirmar).

### 2. Layout

Header “Ancci”; barra de busca; linha de filtros; lista de resultados com painel de detalhes; rodapé de atalhos. Mouse: clique em item/filtro e scroll. A TUI atual (`internal/ui`) já tem tema, lista, detalhes e busca — a home reaproveita essas peças.

### 3. Dados e filtros

`/search` aceita `q`, `genres`, `yearFrom`, `yearTo`, `minScore`, `maxScore`, `format`, `status`, `season`, `country`, `sort` e `cursor`. `page=N` responde 400; a paginação é por `nextCursor` (há `hasMore`). **Não há filtro de idioma no catálogo**: idiomas vêm do watch page (`tracks: dub/sub/ssub`).

### 4. Opções de arquitetura

| Opção | Entrega | Custo | Risco |
|---|---|---|---|
| A. Descoberta + hand-off | Home e filtros; depois ani-cli | Médio | Baixo |
| B. Cliente completo | Episódios, idiomas, qualidade e player no app | Alto | Alto (duplica Miruro) |
| C. Faseado | A agora, B depois, com fallback | Médio→alto | Controlado |

Recomendação: **C**. Começar pela home de descoberta, manter `ani-cli` no caminho de reprodução e evoluir o cliente só onde a UX exigir (idioma, histórico).

### 5. Idiomas

Filtrar o catálogo por idioma exige ler o watch page de cada resultado (24 requisições) e cachear. Alternativa mais barata: escolher áudio/legenda no detalhe (1 requisição) com preferência PT-BR configurável. O ani-cli não filtra idioma; para tocar em PT-BR é preciso resolvedor próprio ou patch/fork.

### 6. Componentes previstos

- `internal/miruro`: HTTP, parser de `/search` (filtros/cursor) e do watch page (episódios, tracks, m3u8), com fixtures HTML.
- `internal/home`: modelo Bubble Tea da home (busca, filtros, resultados, detalhes, mouse).
- `internal/player`: monta o mpv com áudio/legenda escolhidos; reusa `src/ani-mpv`.
- `internal/store`: histórico próprio (JSON) + import do `ani-hsts`.
- Fallback: se o cliente falhar, chama o fluxo atual (ani-cli + TUI de menu).

### 7. Fases

- **A — Home de descoberta**: busca título/gênero, filtros, resultados/detalhes, mouse, hand-off ao ani-cli; `ani "x"` direto preservado.
- **B — Detalhe rico**: episódios, idiomas de áudio/legenda, qualidade e player no app; fallback.
- **C — Histórico e escala**: continuar assistindo, carga incremental (cursor), cache e capas opcionais no kitty.
- **D — Upstream**: `--json` ou fork mínimo se os dados do watch page não bastarem.

## Decisões pendentes

1. Nome/marca no topo: “Ancci”?
2. “Clicável” = mouse de verdade ou só teclado?
3. Alcance: A, B ou C?
4. Idioma: escolher ao tocar, filtrar catálogo ou ambos?
5. Filtros essenciais da primeira versão.
6. Conteúdo da home (continuar, populares, gêneros…).
7. Comportamento de `ani "título"` (direto ou home preenchida).

## O que pode quebrar se for alterado

1. **HTML do Miruro**: parser no Go duplica o shell; mudanças no site quebram os dois se não houver fixture/teste.
2. **Filtro de idioma no catálogo**: 24 watch pages por busca podem gerar rate limit/Cloudflare e home lenta.
3. **Mouse**: regiões clicáveis dependem do layout; redimensionar precisa recalcular.
4. **Dois caminhos de reprodução**: cliente próprio e ani-cli podem divergir em headers/idioma/legenda.
5. **Histórico próprio**: migrar do `ani-hsts` sem perder IDs e progresso.
6. **Escopo**: começar pelo cliente completo multiplica o custo antes de validar a home.

## Arquivos Relacionados

- `docs/00-Projeto.md` — [[00-Projeto]]
- `docs/04-Mudancas/Plano de Implementacao.md` — [[Plano de Implementacao]]
- `docs/02-Modulos/Modulo Generos.md` — [[Modulo Generos]]
- `docs/06-Testes/Plano de Testes.md` — [[Plano de Testes]]
