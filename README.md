# ani-cli-ui

Interface própria para o [ani-cli](https://github.com/pystardust/ani-cli) 5.2, em Go + [Bubble Tea](https://github.com/charmbracelet/bubbletea), instalada **por cima** do pacote do sistema. O `/usr/bin/ani-cli` não é editado: a UI pluga no contrato `ANI_CLI_MENU` e continua funcionando depois de `paru -Syu`.

- Home **ANI CLI** (`ani` sem argumentos) com busca, gênero, ordenação, Continuar/Populares/Novos e mouse
- Detalhe com episódios, áudio/legenda e player no app
- Lista de animes + painel de detalhes
- Busca incremental no topo
- Paleta Ayaka (a mesma do kitty)
- Teclas híbridas (setas + vim) e ajuda com `?`
- Seleção de episódios por intervalo (`⇥` marca, `⏎` confirma)
- Busca por gênero (`ani --genre`) sem fork
- mpv padrão e as 6 ações de pós-episódio

## Requisitos

- Arch Linux com `ani-cli`, `mpv` e `curl-impersonate`
- Go 1.24+ para compilar (o binário não é versionado)

`fzf` só é necessário para o protótipo de fallback.

## Instalar

```bash
cd ~/Projetos/ani-cli-ui
./install.sh          # compila bin/ani-menu e bin/ani-home, cria os symlinks
```

Garanta que `~/.local/bin` está no `PATH` (o fish já adiciona). Confira:

```bash
command -v ani ani-menu
ani -V               # 5.2.0
```

Sem Go, o instalador usa `src/ani-menu.sh` (fzf tematizado).

## Usar

```bash
ani                  # abre a home ANI CLI
ani "naruto"         # busca e abre a UI direto
ani -c               # continuar de onde parou
ani -e 5-8 "naruto"  # intervalo de episódios
ani -d "naruto"      # baixar em vez de tocar
ani --genre          # escolher um gênero na TUI
ani --genre Sci-Fi   # ir direto aos animes do gênero
ani --dub "naruto"   # pedir a trilha dublada
```

`ani` sem argumentos abre a home; com argumentos, o comportamento direto é preservado. `ani-cli` direto continua usando o fzf padrão.

> `-S N` escolhe o N-ésimo resultado do anime **sem abrir o menu de animes**. É útil para scripts e para o smoke test.

## Home ANI CLI

`ani` sem argumentos abre a home:

- **Continuar**: últimos animes do `ani-hsts`; `⏎` retoma no episódio.
- **Populares**: 24 resultados do Miruro, com nota/ano/episódios no detalhe.
- **Novos**: animes da temporada atual, do lançamento mais recente ao mais antigo (datas do AniList).
- **Gêneros**: os 18 gêneros do AniList; escolher um filtra os resultados.
- **Busca**: `/` foca o campo; digitar busca com debounce.
- **Filtros**: gênero, ordenação (Populares/Título/Nota/Ano) e idioma (PT-BR/English).
- **Mouse**: clique seleciona; clique na linha já selecionada abre; roda do mouse rola.

`↑↓/jk` mover · `/` buscar · `Tab`/`1 2 3 4` abas · `o` ordenar · `l` idioma · `⏎` abrir · `r` recarregar · `?` ajuda · `q` sair.

## Novos

A aba **Novos** usa a temporada atual (calculada pelo mês) no filtro do Miruro e as datas de início do AniList para ordenar do lançamento mais recente para o mais antigo. Só entram os já lançados; futuros ficam de fora. Limite: os 24 itens da página do Miruro. Se o AniList falhar, a ordem cai para popularidade e o rodapé avisa.

Um lançamento recém-adicionado pode ainda não ter fontes no Miruro; o detalhe mostra o aviso e `f` tenta o ani-cli. Escolha outro título se acontecer.

## Detalhe e reprodução

Ao abrir um anime, a tela de detalhe mostra:

- **Episódios** à esquerda (1, 2, 3…).
- **Áudio** disponível (Japonês original, Português, English, …).
- **Legenda** disponível (PT-BR, English, … ou Desligada).
- **⏎ tocar** com o player do app.

Teclado: `↑↓/jk` episódio, `a` áudio, `s` legenda, `⏎` tocar, `f` abrir no ani-cli, `esc` voltar. Mouse: clique no episódio/opção; clique de novo no episódio selecionado para tocar.

O padrão é **PT-BR se a fonte oferecer**, senão japonês original com legenda PT; legenda cai para inglês. A lista mostra apenas o que o provedor anuncia — não há garantia de dublagem PT em toda série.

## Buscar por gênero

O Miruro aceita filtro por gênero; o ani-cli não. O wrapper preenche essa lacuna:

```bash
ani --genre                    # seletor com os 18 gêneros do AniList
ani --genre "Slice of Life"    # vai direto aos resultados
ani -g Fantasy -e 1            # flags normais continuam valendo
```

Limitações: só a primeira página (24 títulos), o encadeamento usa o **título exibido** (inglês/romaji) e títulos duplicados podem resolver para outra entrada. `--genre` não combina com `-S` nem `-c`. Detalhes em [`docs/02-Modulos/Modulo Generos.md`](docs/02-Modulos/Modulo%20Generos.md).

## Dublagem e idiomas

O app lê o master HLS de cada provedor para descobrir os idiomas de áudio e os arrays de legenda do watch page. Na prática:

- **Frieren**: áudio PT/EN/ES/FR/DE/IT/JA etc. e legenda PT (Brasil, Crunchyroll, ASS) — validado com mpv real.
- **JJK/Naruto**: áudio japonês/inglês (JJK também alemão); **sem áudio PT** encontrado. Legendas PT existem.
- Legendas são baixadas com o referer do `ssub` e salvas num temp com extensão detectada pelo conteúdo (ASS/VTT/SRT).

O `--dub` direto no ani-cli continua sem escolher idioma; a seleção de verdade está no detalhe do app. A preferência fica em `~/.config/ani-cli-ui/config.json`.

## Atalhos dos menus

| Tecla | Ação |
|---|---|
| digitar | filtra a lista (busca incremental) |
| `↑` `↓` / `ctrl+p` `ctrl+n` | mover |
| `j` `k` | mover no modo navegação |
| `⏎` | selecionar |
| `⇥` (busca) / `espaço` (navegação) | marcar episódio |
| `esc` | limpar busca; com a busca vazia, entra em navegação |
| `/` ou `i` | voltar ao campo de busca |
| `?` | ajuda |
| `q` / `esc` | sair |
| `ctrl+c` | cancelar |

## Desenvolvimento

```text
cmd/ani-home/        home ANI CLI (busca/filtros/mouse) + detalhe
cmd/ani-menu/        entrada: stdin -> itens, /dev/tty -> TUI, stdout -> seleção
internal/menu/       protocolo ANI_CLI_MENU (argv, telas, filtro, modo texto)
internal/miruro/     busca/watch, temporada, parser, áudio/legenda via curl-impersonate
internal/anilist/    datas de lançamento da aba Novos
internal/store/      histórico (ani-hsts) e configuração
internal/ui/         TUI: menus, home, detalhe, tema e testes
src/ani-menu.sh      protótipo fzf (fallback e oráculo de paridade)
src/ani-mpv          wrapper do mpv (segmentos HLS com extensão falsa)
src/ani-genres       lista de gêneros e busca no Miruro
tests/               fixtures, contrato, player, gêneros, home, detalhe, e2e
docs/                vault Obsidian com o mapa completo do projeto
```

```bash
./build.sh                   # bin/ani-menu + bin/ani-home
go test ./... && go vet ./...
tests/contract.sh            # offline, roda nas duas implementações
tests/player.sh              # wrapper do mpv e exportação
tests/genres.sh              # parser, normalização e encadeamento do gênero
tests/home_e2e.py keys       # home offline: teclado
tests/home_e2e.py mouse      # home offline: clique
tests/detail_e2e.py          # detalhe offline: episódios, áudio, legenda, player
tests/genre_e2e.py Sci-Fi    # pty + rede: gênero, escolha e player
tests/smoke.sh naruto        # rede, player falso
tests/e2e.py naruto          # pty + rede: animes -> episódios -> player -> pós-play
pacman -Qkk ani-cli          # confirma que o pacote segue intacto
```

O mapa do projeto, as decisões e os contratos estão em [`docs/00-Projeto.md`](docs/00-Projeto.md). Leia a nota do módulo antes de mexer em cada parte.

## Solução de problemas

**Tela preta, sem áudio, mas o mpv abre.** O Miruro entrega os segmentos HLS com extensões falsas (`.jpg`, `.html`, `.js`…) e o FFmpeg os recusa. Use `ani`, não `ani-cli` direto: o wrapper `src/ani-mpv` aplica `--demuxer-lavf-o=extension_picky=0`. Detalhes em [`ADR-004`](docs/05-Decisoes/ADR-004%20Segmentos%20HLS%20com%20extensao%20falsa.md). Se rodar `ani-cli` direto, exporte `ANI_CLI_PLAYER=src/ani-mpv` (ou use o wrapper).

**Vídeo toca, mas sem áudio.** Confira o sink padrão:

```bash
wpctl get-volume @DEFAULT_AUDIO_SINK@     # "MUTED" ou 0.00?
wpctl set-mute @DEFAULT_AUDIO_SINK@ 0
wpctl set-volume @DEFAULT_AUDIO_SINK@ 0.3
```

**O menu pós-episódio demora a aparecer.** É esperado: com menu externo, o ani-cli faz `wait` no player antes de reabrir o menu.

**`Invalid episode selection`.** A entrada escolhida existe na busca, mas não tem episódios no Miruro (temporada ainda não lançada). Ex.: “Frieren 3rd Season” e “Mahou Part 3”. Escolha “Frieren: Beyond Journey’s End” ou outra entrada com episódios. É uma limitação do upstream, não da UI.

**`nenhum anime encontrado para o gênero`.** Pode ser bloqueio do Cloudflare ou falta de `curl-impersonate`. Confira `src/ani-genres` manualmente:

```bash
~/Projetos/ani-cli-ui/src/ani-genres search "Sci-Fi"
```

**`ani` sem argumentos não abre a home.** Rode `./build.sh` (ou `./install.sh`) para gerar `bin/ani-home`. Sem o binário, o wrapper cai no ani-cli antigo.

**Áudio PT-BR não aparece no detalhe.** A fonte não anunciou português no master HLS. Frieren tem; JJK/Naruto não. A lista de áudio mostra só o que existe; o padrão cai para o original japonês com legenda PT.

**A legenda não aparece no vídeo.** O detalhe baixa a legenda do `ssub` com o referer do provedor e salva num arquivo temporário com a extensão certa; se o provedor bloquear, o vídeo toca sem legenda.
