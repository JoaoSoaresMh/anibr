# ADR-002: Sem Fork e Atualizacao por Pacote

## Status

Aceita (Fase 1). Revisar na Fase 3 se a UI exigir dados que o menu não entrega.

## Contexto

O ani-cli é um script único empacotado no AUR e atualizado pelo `paru -Syu`. Forkar agora significa rebase a cada release e um pacote paralelo para manter. A camada de dados (Miruro) muda com frequência — o 5.2 trocou de provedor (allanime → miruro) — então duplicar o scraping é caro.

## Decisão

Manter `/usr/bin/ani-cli` gerenciado pelo pacote e versionar apenas a camada de UI neste repositório. Atualizações são feitas com `paru -Syu`, seguidas do teste de contrato. Fork fica reservado à Fase 3 e, mesmo lá, com diff mínimo e rebase sobre `upstream/master`.

## Consequências

### Positivas

- Correções de Cloudflare, Miruro e bugs vêm do upstream sem trabalho.
- Nenhum conflito de pacote; `ani-cli -U` continua proibido e desnecessário.
- Repositório pequeno: docs, `src/anibr-menu`, wrapper e testes.

### Negativas

- Refém do contrato não documentado de `menu()`/`nth()`.
- Sem controle sobre mudanças de comportamento que afetem a UI.
- Funcionalidades que exigem dados extras ficam bloqueadas até a Fase 3.

### Trade-offs aceitos

- Manter `ANI_CLI_*` como única API, com teste de fumaça após updates.
- Se o upstream mudar o contrato, adaptar o menu em horas em vez de rebasear um fork inteiro.

## Arquivos Relacionados

- `docs/04-Mudancas/Mapa de Arquivos.md` — [[Mapa de Arquivos]]
- `docs/06-Testes/Plano de Testes.md` — [[Plano de Testes]]
- `/usr/bin/ani-cli` — [[Modulo CLI e Configuracao]]
