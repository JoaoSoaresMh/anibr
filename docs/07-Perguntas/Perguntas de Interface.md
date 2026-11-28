# Perguntas de Interface

## O que é

As 10 decisões de design pendentes com o usuário. Cada resposta vira requisito da Fase 1 (ou gatilho da Fase 3) e é registrada aqui antes da implementação.

## Para que serve

Evitar retrabalho: stack, layout, tema, navegação e escopo definem os arquivos de `src/`, o formato dos fixtures e o texto da UI.

## Onde está

- `docs/07-Perguntas/Perguntas de Interface.md` (este arquivo)
- Respostas também alimentam [[Mapa de Arquivos]] e [[Plano de Implementacao]]

## Do que depende

- [[Contrato do Menu]] — limites técnicos das opções
- [[Arquitetura do Ani-CLI]] — o que a UI pode e não pode receber

## Quem depende dele

- [[Plano de Implementacao]] — bloqueada até as respostas
- [[Mapa de Arquivos]] — nomes e formatos dos arquivos
- [[Plano de Testes]] — fixtures dependem da navegação escolhida

---

## Como funciona

As perguntas estão agrupadas por impacto: stack (1), layout (2–4), interação (5–6), dados (7), reprodução (8–9) e escopo (10). Todas respondidas; o conjunto forma a especificação da Fase 1.

### 1. Stack da UI

- A: Go + Bubble Tea (binário único, rápido)
- B: Python + Textual (iteração rápida, precisa de Python)
- C: Shell + fzf tematizado (protótipo imediato, menos controle)
Resposta: **Go + Bubble Tea**

### 2. Layout dos resultados

- A: lista vertical com painel de detalhes à direita
- B: duas colunas (lista + episódios)
- C: lista simples em tela cheia
Resposta: **Lista + painel de detalhes à direita**

### 3. Tema visual

- A: herdar Ayaka do kitty (`#36283d`, `#8BB8E9`)
- B: Catppuccin Mocha
- C: monocromático/alto contraste
Resposta: **Herdar Ayaka do kitty** (`#36283d`, `#8BB8E9`, `#60486d`)

### 4. Densidade

- A: compacta (muitos itens por tela)
- B: confortável (espaçamento, ícones)
- C: adaptativa à largura do terminal
Resposta: **Confortável** (espaçamento e ícones)

### 5. Navegação e atalhos

- A: vim (`j/k`, `h/l`, `/`, `q`)
- B: setas + Enter/Esc
- C: híbrido (ambos) com ajuda `?`
Resposta: **Híbrido** (setas + vim) com ajuda `?`

### 6. Busca

- A: campo no topo, filtro incremental
- B: modal separado
- C: reaproveitar a busca do ani-cli (query via argumento)
Resposta: **Campo no topo com filtro incremental**

### 7. Capas e metadados

- A: só texto na Fase 1
- B: metadados via AniList/Miruro (exige Fase 3/fork)
- C: texto agora, gancho para metadados depois
Resposta: **Texto agora, gancho para metadados na Fase 3**

### 8. Player

- A: mpv padrão (sem mudanças)
- B: wrapper de mpv com OSD/atalhos próprios
- C: player embutido no terminal (experimental)
Resposta: **mpv padrão**

### 9. Pós-episódio

- A: manter as 6 ações atuais
- B: enxugar para `next`/`quit`
- C: adicionar autoplay do próximo episódio
Resposta: **Manter as 6 ações atuais**

### 10. Escopo da primeira entrega

- A: protótipo fzf tematizado (horas)
- B: TUI completa da Fase 1 (dias)
- C: incremental: protótipo agora, TUI depois
Resposta: **Incremental**: protótipo fzf tematizado agora, TUI em Go depois

## O que pode quebrar se for alterado

1. **Stack escolhida sem checar dependências**: Textual exige Python e pipx; Bubble Tea exige Go; o wrapper `bin/anibr` precisa refletir isso.
2. **Layout com capas sem Fase 3**: prometer pôsteres na Fase 1 gera expectativa que o contrato do menu não cumpre.
3. **Tema divergente do kitty**: cores fixas fora da paleta Ayaka criam contraste ruim e quebram a sensação de integração.
4. **Atalhos conflitantes com o player**: `q` no menu e `q` no mpv precisam de contexto claro para não encerrar a coisa errada.
5. **Escopo ambíguo**: sem decisão entre protótipo e TUI, o `Plano de Implementacao` não tem critério de aceite.

## Arquivos Relacionados

- `docs/04-Mudancas/Plano de Implementacao.md` — [[Plano de Implementacao]]
- `docs/06-Testes/Contrato do Menu.md` — [[Contrato do Menu]]
- `docs/05-Decisoes/ADR-001 UI Externa via ANI_CLI_MENU.md` — [[ADR-001 UI Externa via ANI_CLI_MENU]]
