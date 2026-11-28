# Projeto: Ani-CLI UI

Camada de interface própria para o [ani-cli](https://github.com/pystardust/ani-cli), construída **por cima** do pacote do sistema (`/usr/bin/ani-cli`, versão 5.2.0), sem editar arquivos gerenciados pelo pacman. Objetivo: uma UI mais intuitiva, mantendo compatibilidade com as atualizações do upstream.

Este vault é a ferramenta de trabalho da implementação: consulte a nota afetada antes de mexer em cada parte do código.

## Estado atual

- Upstream `master` `90238a8` (25/11/2026) é **idêntico** ao pacote instalado `ani-cli 5.2-1` do AUR.
- As 10 decisões de interface foram tomadas em [[Perguntas de Interface]]: Go + Bubble Tea, lista + detalhes, paleta Ayaka, densidade confortável, teclas híbridas com `?`, busca no topo, texto sem capas na Fase 1, mpv padrão, 6 ações no pós-play, entrega incremental.
- Fase 1A **concluída**: `src/ani-menu.sh` (fzf + Ayaka), `bin/ani`, symlinks em `~/.local/bin`, contrato offline e smoke test passando. Ver [[Modulo UI Prototipo]].
- Próximo passo: Fase 1B (TUI em Go + Bubble Tea), reaproveitando as mesmas fixtures — ver [[Plano de Implementacao]].
- Go 1.27.1 já instalado; sem dependência nova para a 1B.

## Mapa do vault

### Fundação

- [[Arquitetura do Ani-CLI]]: camadas reais do script, do parse de argumentos até o mpv, e onde a UI se encaixa.

### Módulos

- [[Modulo CLI e Configuracao]]: argumentos, variáveis `ANI_CLI_*`, dependências, help/version/update.
- [[Modulo Menu e Contrato de UI]]: `menu()` e `nth()`, o contrato stdin/stdout que permite trocar a interface.
- [[Modulo UI Prototipo]]: implementação da Fase 1A (fzf + tema Ayaka), wrapper e costuras de teste.
- [[Modulo Camada Miruro]]: scraping (busca, episódios, m3u8, tracks) e formato dos IDs.
- [[Modulo Reproducao e Download]]: seleção de qualidade, montagem do comando do player e download.
- [[Modulo Historico]]: arquivo `~/.local/state/ani-cli/ani-hsts` e re-resolução de IDs.

### Fluxos

- [[Fluxo Busca e Selecao]]: da query ao `anime_id` e à lista de episódios.
- [[Fluxo Reproducao]]: do episódio escolhido ao player e ao menu pós-episódio.
- [[Fluxo Download]]: `-d`, `yt-dlp`/`ffmpeg`, legendas e áudio.

### Mudanças planejadas

- [[Mapa de Arquivos]]: o que existe hoje na máquina e o que será criado/alterado, por fase.
- [[Plano de Implementacao]]: fases, critérios de aceite e ordem de execução.

### Decisões

- [[ADR-001 UI Externa via ANI_CLI_MENU]]: por que a UI pluga no menu em vez de reescrever o script.
- [[ADR-002 Sem Fork e Atualizacao por Pacote]]: por que não forkar agora e como manter compatibilidade.

### Testes

- [[Contrato do Menu]]: protocolo detalhado com casos de borda e exemplos reais.
- [[Plano de Testes]]: fixtures, teste de fumaça após atualização e player falso.

### Interface

- [[Perguntas de Interface]]: as 10 decisões pendentes com o usuário (respostas serão registradas aqui).

## Regras de trabalho

1. Antes de alterar um arquivo, ler a nota do módulo/fluxo correspondente.
2. Nada em `/usr/bin` ou `/usr/share` é editado; só `~/.local`, `~/.config` e este repositório.
3. Toda mudança de comportamento atualiza a nota afetada e o [[Plano de Implementacao]].
4. Rodar `python3 ~/.config/opencode/skills/obsidian-docs/scripts/vault_check.py docs` após editar o vault.
