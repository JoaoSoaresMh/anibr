# ADR-003: TUI em Go com UI no /dev/tty

## Status

Aceita (Fase 1B).

## Contexto

O contrato do menu entrega os itens pelo stdin e lê a seleção no stdout. Uma TUI como Bubble Tea, por padrão, lê as teclas do stdin e desenha no stdout — exatamente os dois canais que o ani-cli está usando para dados. Além disso, o menu é chamado dentro de pipelines (`... | nth`), então `stdin`/`stdout` não são um terminal interativo.

As opções eram: continuar só com fzf tematizado, usar Python/Textual, ou separar explicitamente dados (stdin/stdout) e terminal (`/dev/tty`).

## Decisão

Implementar a TUI em **Go + Bubble Tea**, com a seguinte divisão:

- itens lidos do **stdin** até o EOF;
- interface lida e desenhada no **`/dev/tty`** aberto em `O_RDWR`;
- **stdout** intocado até o fim, recebendo apenas a seleção crua.

O protótipo fzf (`src/anibr-menu.sh`) permanece como fallback e oráculo de paridade. O binário é gerado por `build.sh` e ignorado no git; `install.sh` o compila e aponta o symlink.

## Consequências

### Positivas

- Funciona onde o fzf funcionava, inclusive dentro de pipes do ani-cli.
- UI própria: lista + painel de detalhes, busca incremental, marcas e ajuda.
- Binário único, sem runtime extra; contrato testável offline com `--filter`.
- Mesmas fixtures provam paridade entre o protótipo e a TUI.

### Negativas

- Testar teclas exige um pty (ver `tests/e2e.py`).
- `ESC` isolado depende do parser do Bubble Tea; `ESC ESC` chega como `alt+esc` e é normalizado no modelo.
- O binário precisa ser recompilado após mudanças; não é versionado.
- Dependência de módulos Go (bubbletea/lipgloss) fixada no `go.mod`.

### Trade-offs aceitos

- Trocar a simplicidade do fzf por controle de layout, mantendo o fzf como rede de segurança.
- Assumir Linux/Arch com `/dev/tty` disponível, que é o alvo do projeto.

## Arquivos Relacionados

- `cmd/anibr-menu/main.go` — [[Modulo UI TUI]]
- `internal/menu/protocol.go` — [[Contrato do Menu]]
- `docs/04-Mudancas/Plano de Implementacao.md` — [[Plano de Implementacao]]
