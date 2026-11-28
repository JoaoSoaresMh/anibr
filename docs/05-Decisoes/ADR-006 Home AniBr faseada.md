# ADR-006: Home AniBr faseada

## Status

Aceita e implementada (Fase A).

## Contexto

Hoje `anibr` sem argumentos cai no prompt de busca do ani-cli e depois em menus de animes/episódios. A experiência tem muitas etapas e não tem descoberta (continuar, populares, gêneros) nem mouse.

O objetivo é uma home em tela cheia, mas o ani-cli continua sendo a fonte de episódios/mídia e o caminho mais estável contra mudanças do Miruro.

## Decisão

- `anibr` sem argumentos abre a home com cabeçalho **AniBr**; `anibr "título"` continua indo direto à busca.
- Home com busca, filtros (gênero, título, ordenação, idioma), Continuar, Populares e Explorar gêneros.
- Teclado **+ mouse completo** (clique e scroll).
- Entrega **faseada**: Fase A é descoberta + hand-off; o cliente completo (episódios/idiomas/qualidade no app) vem depois.
- Hand-off: o item escolhido chama `anibr -S 1 "<título exibido>"` com `ANI_CLI_EXACT=1`; “Continuar” usa `-e <episódio>`.
- Fallback: se a home custom falhar, o `bin/anibr` usa o fluxo atual.

## Consequências

### Positivas

- Entrega valor rápido e valida a home antes de duplicar a camada Miruro.
- Mantém a reprodução no ani-cli, com o wrapper de HLS e o menu atuais.
- `anibr "título"` preserva scripts e hábitos.
- Mouse e filtros melhoram a descoberta sem quebrar o teclado.

### Negativas

- Duas etapas visuais: home própria e menus do ani-cli (episódios/qualidade).
- Idioma PT-BR ainda não toca na Fase A; só a preferência fica registrada.
- Um binário novo (`anibr-home`) e mais um caminho para testar.

### Trade-offs aceitos

- Hand-off por título exato em vez de injeção de ID; simples, mas sujeito a títulos duplicados.
- Home faseada em vez de um cliente completo de uma vez.
- Mouse como cidadão de primeira classe, com hit-testing e resize.

## Alternativas descartadas

1. **Cliente completo já**: maior risco e retrabalho antes de validar a home.
2. **Só descoberta sem home**: não resolve a experiência; mantém os menus atuais.
3. **Fork do ani-cli**: rebase e pacote paralelo; fica para a Fase D se necessário.

## Arquivos Relacionados

- `docs/04-Mudancas/Plano da Interface Principal.md` — [[Plano da Interface Principal]]
- `bin/anibr` — [[Mapa de Arquivos]]
- `docs/05-Decisoes/ADR-002 Sem Fork e Atualizacao por Pacote.md` — [[ADR-002 Sem Fork e Atualizacao por Pacote]]
- `docs/06-Testes/Plano de Testes.md` — [[Plano de Testes]]
