# Plano de Implementacao

## O que é

Sequência de fases para entregar a UI sem fork, com critérios de aceite verificáveis e dependências explícitas das decisões de interface.

## Para que serve

É o checklist de execução. Cada tarefa concluída é marcada aqui e a nota do módulo correspondente é atualizada.

## Onde está

- `docs/04-Mudancas/Plano de Implementacao.md` (este arquivo)
- Código futuro: `src/`, `bin/`, `tests/`

## Do que depende

- [[Perguntas de Interface]] — bloqueia o design da Fase 1
- [[Contrato do Menu]] — especificação técnica
- [[Mapa de Arquivos]] — destinos exatos
- [[ADR-001 UI Externa via ANI_CLI_MENU]]

## Quem depende dele

- [[00-Projeto]] — estado do projeto
- [[Plano de Testes]] — ordem dos testes
- [[Mapa de Arquivos]] — arquivos por fase

---

## Como funciona

### Fase 0 — Mapeamento (concluída)

- [x] Clonar upstream e confirmar paridade com o pacote (`90238a8` == 5.2.0).
- [x] Mapear funções, variáveis, formatos de dados e fluxos.
- [x] Criar este vault e validar com `vault_check.py`.
- [x] Registrar as 10 respostas de [[Perguntas de Interface]].

### Fase 1 — Adapter de menu + wrapper
Decisões aplicáveis: **Go + Bubble Tea**, **lista + painel de detalhes**, **Ayaka**, **confortável**, **híbrido com ajuda `?`**, **busca no topo**, **texto agora**, **mpv padrão**, **6 ações no pós-play**, **entrega incremental**.

#### 1A — Protótipo fzf tematizado

- [x] `src/ani-menu.sh`: tema Ayaka, prompt/header, preview, modo texto quando stdin vazio.
- [x] `bin/ani`: exporta `ANI_CLI_MENU` e `ANI_CLI_MENU_FLAGS` e chama `/usr/bin/ani-cli`.
- [x] Fixtures reais: busca, animes, episódios, qualidade, pós-play, stdin vazio.
- [x] `tests/contract.sh`: cada fixture devolve linha válida, sem decoração.
- [x] Teste de fumaça com player falso (sem abrir vídeo).
- [x] Symlinks em `~/.local/bin` e validação com `command -v`.
- [x] Atualizar [[Mapa de Arquivos]] e esta nota.

Aceite 1A (28/11/2026): busca textual abre, Esc cancela sem erro, player falso recebe o episódio e `pacman -Qkk ani-cli` segue limpo.

#### 1B — TUI em Go + Bubble Tea

- [x] `go mod init` e estrutura `cmd/` + `internal/`.
- [x] Layout lista + painel de detalhes, densidade confortável, paleta Ayaka.
- [x] Teclas híbridas (setas + vim), `?` com ajuda, `q`/Esc para sair.
- [x] Campo de busca fixo no topo com filtro incremental.
- [x] Modo texto (stdin vazio), seleção única, intervalo e cancelamento.
- [x] Testes `go test` dos parsers de linha e do protocolo.
- [x] Trocar o symlink `~/.local/bin/ani-menu` para o binário Go.
- [x] Manter `tests/contract.sh` passando (mesmas fixtures, agora nas duas implementações).
- [x] Teste e2e por pty: animes → episódios → player falso → pós-play → saída limpa.

Aceite 1B (verificado em 28/11/2026): paridade funcional com 1A, sem regressão no contrato; `go vet` limpo; `go test ./...` verde; binário único em `bin/ani-menu` (3,4 MB).

#### 1C — Reprodução (correção)

- [x] Diagnosticar segmentos com extensão falsa (`not in allowed_segment_extensions`).
- [x] `src/ani-mpv` com `--demuxer-lavf-o=extension_picky=0`.
- [x] `bin/ani` exporta o wrapper sem sobrescrever `ANI_CLI_PLAYER` e sem afetar `-d`.
- [x] `tests/player.sh` e validação headless com mpv real (h264 + aac, sem 403).

Aceite 1C (28/11/2026): `ani "naruto"` reproduz vídeo e áudio; `ani-cli` direto continua sem a correção (documentado). Detalhes em [[Modulo Player Wrapper]] e [[ADR-004 Segmentos HLS com extensao falsa]].

### Fase 2 — Player wrapper (opcional)

Base: `src/ani-mpv` já existe e repassa tudo (correção 1C). Falta IPC/OSD.

- [x] Wrapper de mpv repassando `--referrer`, `Origin`, `--sub-file` e `--audio-file`.
- [ ] Adicionar `--input-ipc-server` e OSD/atalhos (próximo episódio, pular abertura).
- [ ] `~/.config/ani-cli-ui/player.conf` para flags e atalhos.
- [ ] Teste com stream real e com `--no-detach`.

Aceite: nenhuma flag do ani-cli é engolida; o menu pós-play continua funcionando; sair do mpv encerra o IPC.

### Fase 3 — Dados ricos (condicional)

Só entra se as respostas exigirem capa/sinopse/IDs no menu.

- [ ] Avaliar issue upstream para `--json` e melhorar a mensagem de `ep_list` vazio (hoje "Invalid episode selection").
- [ ] Se não houver, fork mínimo + `packaging/PKGBUILD`.
- [ ] Rebase documentado: `git fetch upstream && git rebase upstream/master`.

Aceite: UI mostra metadados sem quebrar `-c`, `-S`, `-d`.

### Rotina após cada atualização do ani-cli

1. `pacman -Q ani-cli` e comparar com a versão testada (5.2.0).
2. `go test ./...` e `go vet ./...`.
3. `./build.sh && tests/contract.sh` (protótipo e TUI).
4. Teste de fumaça com player falso e, se possível, `tests/e2e.py`.
5. Se o contrato mudou, atualizar [[Contrato do Menu]] antes de corrigir o código.

## O que pode quebrar se for alterado

1. **Pular a Fase 0/1**: implementar UI antes de fixar o contrato gera retrabalho quando o upstream mudar `nth`.
2. **Fase 2 sem Fase 1**: player customizado sem menu customizado cria duas fontes de configuração divergentes.
3. **Fork prematuro**: começar pela Fase 3 multiplica o custo de cada release do upstream.
4. **Symlinks antes do código**: `~/.local/bin/ani` apontando para arquivo inexistente quebra `ani` silenciosamente.
5. **Não atualizar o vault**: decisões mudam e o mapa passa a mentir, induzindo edições no arquivo errado.

## Arquivos Relacionados

- `docs/04-Mudancas/Mapa de Arquivos.md` — [[Mapa de Arquivos]]
- `docs/06-Testes/Plano de Testes.md` — [[Plano de Testes]]
- `docs/07-Perguntas/Perguntas de Interface.md` — [[Perguntas de Interface]]
