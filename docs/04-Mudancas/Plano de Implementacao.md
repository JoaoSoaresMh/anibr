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
- [ ] Registrar as 10 respostas de [[Perguntas de Interface]].

### Fase 1 — Adapter de menu + wrapper

Entregáveis: `src/ani-menu`, `bin/ani`, symlinks, fixtures, `tests/contract.sh`.

- [ ] Implementar `ani-menu` conforme [[Contrato do Menu]] (TUI escolhida após as respostas).
- [ ] Implementar `bin/ani` exportando `ANI_CLI_MENU` e `ANI_CLI_MENU_FLAGS`.
- [ ] Criar fixtures reais: busca, animes, episódios, qualidade, pós-play, stdin vazio.
- [ ] `tests/contract.sh`: cada fixture entra no menu e devolve linha válida.
- [ ] Teste de fumaça com player falso (sem abrir vídeo).
- [ ] Symlinks em `~/.local/bin` e validação com `command -v`.
- [ ] Atualizar [[Mapa de Arquivos]] e esta nota.

Aceite:
- `ani -S 1 -e 1 "naruto"` chega ao "Playing episode 1" com o player falso.
- Busca sem query abre o campo de texto da UI.
- Cancelar (Esc) sai sem stack trace e sem "Invalid selection".
- `/usr/bin/ani-cli` intacto (`pacman -Qkk ani-cli` limpo).

### Fase 2 — Player wrapper (opcional)

Entregáveis: `src/ani-player`, `~/.config/ani-cli-ui/player.conf`, `bin/ani` ajustado.

- [ ] Wrapper de mpv com `--input-ipc-server`.
- [ ] OSD/atalhos próprios (próximo episódio, pular abertura).
- [ ] Repassar `--referrer`, `Origin`, `--sub-file`, `--audio-file` sem perder nada.
- [ ] Teste com stream real e com `--no-detach`.

Aceite: nenhuma flag do ani-cli é engolida; o menu pós-play continua funcionando; sair do mpv encerra o IPC.

### Fase 3 — Dados ricos (condicional)

Só entra se as respostas exigirem capa/sinopse/IDs no menu.

- [ ] Avaliar issue upstream para `--json` (preferencial).
- [ ] Se não houver, fork mínimo + `packaging/PKGBUILD`.
- [ ] Rebase documentado: `git fetch upstream && git rebase upstream/master`.

Aceite: UI mostra metadados sem quebrar `-c`, `-S`, `-d`.

### Rotina após cada atualização do ani-cli

1. `pacman -Q ani-cli` e comparar com a versão testada (5.2.0).
2. Rodar `tests/contract.sh`.
3. Rodar teste de fumaça com player falso.
4. Se o contrato mudou, atualizar [[Contrato do Menu]] antes de corrigir o código.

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
