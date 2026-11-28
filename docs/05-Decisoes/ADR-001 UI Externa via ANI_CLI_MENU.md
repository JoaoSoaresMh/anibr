# ADR-001: UI Externa via ANI_CLI_MENU

## Status

Aceita (Fase 1).

## Contexto

O ani-cli 5.2 não tem plugin, tema nem arquivo de config. Toda interação passa por `menu()` (linha 9), que já aceita qualquer executável via `ANI_CLI_MENU` e repassa `[flags] "prompt"` com os itens no stdin. Reescrever menus embutidos exigiria fork imediato.

## Decisão

Construir a nova UI como um executável externo plugado em `ANI_CLI_MENU`, com um wrapper `bin/anibr` que exporta a variável e chama `/usr/bin/ani-cli`. Nenhum arquivo do pacote é alterado.

A implementação atual é a TUI em Go (`bin/anibr-menu`), com o protótipo fzf (`src/anibr-menu.sh`) mantido como fallback. O detalhamento da separação stdin/stdout/`/dev/tty` está em [[ADR-003 TUI em Go com UI no tty]].

## Consequências

### Positivas

- Atualizações do pacote não removem a UI.
- Um único componente troca busca, resultados, episódios, qualidade e pós-play.
- [[Contrato do Menu]] pode ser testado isoladamente com fixtures, nas duas implementações.
- Trocar a tecnologia da UI (fzf → Go) sem tocar no ani-cli.

### Negativas

- Limite de dados: o menu recebe `N título`/episódios, sem capa, sinopse ou ID.
- O protocolo não é documentado oficialmente; depende de `menu()`/`nth()`.
- Execução não interativa é desviada para `dmenu`/`rofi` (linhas 510–513).
- Com menu custom, o pós-play só aparece após o player fechar (`wait`, linha 442).

### Trade-offs aceitos

- Abrir mão de capas/metadados na Fase 1 em troca de zero fork.
- Aceitar fzf como backend no primeiro protótipo e trocar depois sem mudar o wrapper.

## Arquivos Relacionados

- `/usr/bin/ani-cli` — [[Modulo Menu e Contrato de UI]]
- `docs/06-Testes/Contrato do Menu.md` — [[Contrato do Menu]]
- `docs/04-Mudancas/Plano de Implementacao.md` — [[Plano de Implementacao]]
