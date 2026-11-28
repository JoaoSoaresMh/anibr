# Projeto: AniBr

Camada de interface própria para o [ani-cli](https://github.com/pystardust/ani-cli), construída **por cima** do pacote do sistema (`/usr/bin/ani-cli`, versão 5.2.0), sem editar arquivos gerenciados pelo pacman. Objetivo: uma UI mais intuitiva, mantendo compatibilidade com as atualizações do upstream.

Este vault é a ferramenta de trabalho da implementação: consulte a nota afetada antes de mexer em cada parte do código.

## Estado atual

- Upstream `master` `90238a8` (25/11/2026) é **idêntico** ao pacote instalado `ani-cli 5.2-1` do AUR.
- As 10 decisões de interface foram tomadas em [[Perguntas de Interface]]: Go + Bubble Tea, lista + detalhes, paleta Ayaka, densidade confortável, teclas híbridas com `?`, busca no topo, texto sem capas na Fase 1, mpv padrão, 6 ações no pós-play, entrega incremental.
- Fase 1A **concluída**: `src/anibr-menu.sh` (fzf + Ayaka), wrapper, symlinks, contrato offline e smoke test. Ver [[Modulo UI Prototipo]].
- Fase 1B **concluída**: TUI em Go/Bubble Tea (`bin/anibr-menu`) com lista + detalhes, busca incremental, marcas e ajuda; `~/.local/bin/anibr-menu` aponta para o binário. Ver [[Modulo UI TUI]].
- Correção 1C **concluída**: o Miruro entrega segmentos HLS com extensão falsa e o mpv não abria (tela preta). `src/anibr-mpv` injeta `extension_picky=0`; `bin/anibr` o exporta como player. Ver [[Modulo Player Wrapper]].
- Fase 1D **concluída**: busca por gênero com `anibr --genre [gênero]` (seletor na TUI) via `src/anibr-genres`; sem fork. Ver [[Modulo Generos]].
- Limitação upstream: temporadas sem episódios no Miruro (ex.: Frieren 3rd Season) morrem com `Invalid episode selection`; escolher outra entrada. Ver [[Modulo Camada Miruro]].
- Idiomas: o detalhe lista áudio/legenda e aplica PT-BR quando a fonte oferece (Frieren tem; JJK/Naruto não têm áudio PT). `ani-cli` direto continua só com legenda inglesa. Ver [[Modulo Detalhe]].
- Home “AniBr” **Fase A concluída**: `anibr` sem argumentos abre a home com busca/gênero/ordenação, preferência de idioma, mouse, Continuar/Populares/Novos/Gêneros e hand-off. Ver [[Modulo Home]].
- Fase B **concluída**: detalhe com episódios, áudio/legenda, download de legenda e player no app; fallback `f` para o ani-cli. Ver [[Modulo Detalhe]].
- Aba **Novos** concluída: temporada atual via Miruro + datas do AniList, do lançamento mais recente ao mais antigo. Ver [[ADR-008 Novos por temporada com AniList]].
- Ambiente: o sink padrão do PipeWire estava mudo/0% e foi desmutado a 30% em 28/11/2026 (não é código).
- Testes: `go test ./...`, contrato, player, gêneros, home, detalhe, smoke e e2e por pty — todos verdes em 28/11/2026.
- Go 1.27.1 instalado; módulo declara `go 1.24.0`.

## Mapa do vault

### Fundação

- [[Arquitetura do Ani-CLI]]: camadas reais do script, do parse de argumentos até o mpv, e onde a UI se encaixa.

### Módulos

- [[Modulo CLI e Configuracao]]: argumentos, variáveis `ANI_CLI_*`, dependências, help/version/update.
- [[Modulo Menu e Contrato de UI]]: `menu()` e `nth()`, o contrato stdin/stdout que permite trocar a interface.
- [[Modulo UI TUI]]: implementação principal (Go/Bubble Tea), separação tty/stdout e integração.
- [[Modulo UI Prototipo]]: protótipo da Fase 1A (fzf + Ayaka), mantido como fallback e oráculo de paridade.
- [[Modulo Player Wrapper]]: `src/anibr-mpv`, que corrige os segmentos HLS com extensão falsa.
- [[Modulo Generos]]: `anibr --genre`, lista de gêneros e busca no Miruro sem fork.
- [[Modulo Home]]: home AniBr, busca/filtros, mouse, hand-off e preferência de idioma.
- [[Modulo Detalhe]]: episódios, áudio/legenda, download de legenda e player no app.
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
- [[Plano da Interface Principal]]: plano da home “AniBr”, filtros e decisões de produto.

### Decisões

- [[ADR-001 UI Externa via ANI_CLI_MENU]]: por que a UI pluga no menu em vez de reescrever o script.
- [[ADR-002 Sem Fork e Atualizacao por Pacote]]: por que não forkar agora e como manter compatibilidade.
- [[ADR-003 TUI em Go com UI no tty]]: por que Bubble Tea e como separar dados (stdin/stdout) da interface (`/dev/tty`).
- [[ADR-004 Segmentos HLS com extensao falsa]]: por que um wrapper de mpv injeta `extension_picky=0`.
- [[ADR-005 Busca por genero sem fork]]: por que o gênero usa `?genres=` e o título exato.
- [[ADR-006 Home AniBr faseada]]: por que a home vem antes do cliente completo e como faz o hand-off.
- [[ADR-007 Idioma como preferencia no detalhe]]: por que idioma é preferência, não filtro de catálogo.
- [[ADR-008 Novos por temporada com AniList]]: por que a aba Novos usa o AniList para datas.

### Testes

- [[Contrato do Menu]]: protocolo detalhado com casos de borda e exemplos reais.
- [[Plano de Testes]]: fixtures, teste de fumaça após atualização e player falso.

### Interface

- [[Perguntas de Interface]]: as 10 decisões de design, todas respondidas e refletidas na implementação.

## Documentação pública

- `README.md`: inglês, porta de entrada do repositório.
- `README.pt-BR.md`: português.
- `CONTRIBUTING.md`: como rodar os testes e enviar mudanças.
- `LICENSE`: GPL-3.0.
- `NOTICE`: crédito ao ani-cli pelo parsing adaptado.

O módulo Go usa `github.com/yourname/anibr` como placeholder até o repositório ganhar o usuário e a URL finais.

## Regras de trabalho

1. Antes de alterar um arquivo, ler a nota do módulo/fluxo correspondente.
2. Nada em `/usr/bin` ou `/usr/share` é editado; só `~/.local`, `~/.config` e este repositório.
3. Toda mudança de comportamento atualiza a nota afetada e o [[Plano de Implementacao]].
4. Rodar `python3 ~/.config/opencode/skills/obsidian-docs/scripts/vault_check.py docs` após editar o vault.
