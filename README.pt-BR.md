# AniBr

[English](README.md) | **Português**

O AniBr é uma interface de terminal para o [ani-cli](https://github.com/pystardust/ani-cli). Ele coloca uma home com busca, temporada atual e histórico na frente dos menus do ani-cli, e uma tela de detalhe onde você escolhe episódio, áudio e legenda. O ani-cli continua buscando no Miruro e abrindo o player.

O comando é `anibr`.

## O que ele faz

- Home com quatro abas: Continuar, Populares, Novos e Gêneros.
- Busca por título e filtro por gênero.
- Ordenação da lista por popularidade, título, nota ou ano.
- Aba Novos com a temporada atual, do lançamento mais recente para o mais antigo.
- Detalhe com episódios, idiomas de áudio, legendas e o botão de tocar.
- Teclado e mouse.
- Áudio em PT-BR quando a fonte oferece. Legenda em PT-BR quando existe.
- Fallback para o ani-cli com `f` quando um título não resolve.

O AniBr chama o `ani-cli` instalado pelo `ANI_CLI_MENU`. Ele não altera o `/usr/bin/ani-cli`, então `paru -Syu` não apaga a interface.

## Requisitos

- Linux. Testo no Arch Linux com kitty e fish.
- [ani-cli](https://github.com/pystardust/ani-cli) 5.2.
- `mpv`.
- `curl-impersonate`. O Miruro bloqueia curl comum.
- Go 1.24 ou mais novo para compilar. O repositório não inclui binários.
- `fzf` só para o menu protótipo e para os testes de contrato do shell.

## Instalar

```bash
git clone https://github.com/JoaoSoaresMh/anibr.git
cd anibr
./install.sh
```

O `install.sh` compila `bin/anibr-menu` e `bin/anibr-home`, e cria os links `anibr` e `anibr-menu` em `~/.local/bin`. Deixe essa pasta no `PATH`. O instalador remove os links antigos `ani` e `ani-menu` quando eles apontam para este repositório.

Sem Go, o instalador usa o protótipo em `src/anibr-menu.sh`.

## Usar

```bash
anibr                       # abre a home
anibr "frieren"             # busca direta pelo título
anibr --genre               # escolhe um gênero na interface
anibr --genre "Slice of Life"
anibr -c                    # continua pelo histórico do ani-cli
anibr -e 5-8 "frieren"      # intervalo de episódios
anibr -d "frieren"          # baixa em vez de tocar
```

`anibr` sem argumentos abre a interface. Com argumentos, repassa tudo para o ani-cli. O `--dub` direto mantém o comportamento do ani-cli; para escolher idioma, use a tela de detalhe.

## Atalhos da home

| Tecla | Ação |
|---|---|
| `/` ou `i` | foca a busca |
| `↑` `↓` ou `j` `k` | move |
| `Tab`, `Shift+Tab`, `1` `2` `3` `4` | troca de aba |
| `o` | alterna a ordenação (fixa em Novos) |
| `l` | alterna a preferência de idioma |
| `Enter` | abre o título selecionado |
| `r` | recarrega |
| `?` | mostra a ajuda |
| `q` ou `Esc` | sai |

Mouse: um clique seleciona, clicar de novo na linha selecionada abre, e a roda rola a lista.

## Atalhos do detalhe

| Tecla | Ação |
|---|---|
| `↑` `↓` ou `j` `k` | escolhe o episódio |
| `a` | alterna o áudio |
| `s` | alterna a legenda |
| `Enter` | toca |
| `f` | abre o título atual no ani-cli |
| `r` | recarrega o watch page |
| `Esc` | volta para a home |

A tela de detalhe lê os idiomas de áudio no master HLS e as legendas no watch page. Ela mostra o que o Miruro tem, inclusive quando um lançamento recente ainda não tem fonte.

## Players

O AniBr abre episódios com mpv pelo `src/anibr-mpv`. Se você prefere o Celluloid, o repositório inclui `src/anibr-celluloid`. Ele traduz as opções usadas no detalhe (`referrer`, headers, legenda, idioma do áudio, título) para as flags `--mpv-*` do Celluloid e mantém o ajuste de extensão do HLS.

```bash
export ANIBR_MPV="$PWD/src/anibr-celluloid"
anibr
```

No fish:

```fish
set -gx ANIBR_MPV "$PWD/src/anibr-celluloid"
```

O wrapper cai para o mpv se o Celluloid não estiver instalado. Continuar e o fallback `f` seguem no `src/anibr-mpv`.

## Como o idioma é escolhido

Padrões:

1. Áudio: PT-BR quando a fonte anuncia. Se não tiver, japonês original.
2. Legenda: PT-BR, depois inglês, depois desligada.

A preferência fica em `~/.config/anibr/config.json`. A configuração antiga em `~/.config/ani-cli-ui/config.json` é lida uma vez e migrada.

Exemplos do catálogo atual do Miruro:

- Frieren tem áudio em português, inglês, espanhol, francês, alemão, italiano e japonês. Também tem legenda em português do Brasil.
- Jujutsu Kaisen tem áudio em japonês, inglês e alemão. Tem legenda em português.
- Naruto e One Piece não mostraram áudio em português nas minhas verificações. Têm legenda em português.

A tela de detalhe lista só as faixas que a fonte oferece. Ela não filtra o catálogo por idioma.

## Novos

A aba Novos calcula a temporada pelo mês, pede essa temporada ao Miruro e usa as datas de início do AniList para ordenar do mais recente para o mais antigo. Os títulos que ainda não começaram ficam de fora.

A página do Miruro traz 24 títulos. Se o AniList falhar, a aba mantém a ordem do Miruro e avisa no rodapé. Um título pode aparecer aqui antes de o Miruro ter streams; o detalhe mostra o erro e `f` tenta o ani-cli.

## Limites conhecidos

- 24 resultados por busca. A paginação por cursor ainda não está na interface.
- Áudio em PT-BR depende da fonte.
- O hand-off e o fallback usam o título exibido. Títulos duplicados podem cair em outra entrada.
- Mudanças no HTML do Miruro podem quebrar o parser. O `f` no detalhe serve de saída.
- O caminho por título exato pode falhar com um `+` literal.
- O detalhe baixa a legenda para um arquivo temporário e apaga quando o player fecha.

## Testes

```bash
go test ./...
go vet ./...
./build.sh
./tests/contract.sh
./tests/player.sh
./tests/genres.sh
./tests/home_e2e.py keys
./tests/home_e2e.py mouse
./tests/detail_e2e.py
```

Os testes de rede são opcionais e precisam do Miruro, do Cloudflare e do ani-cli instalado:

```bash
./tests/smoke.sh naruto
./tests/e2e.py naruto
./tests/genre_e2e.py Sci-Fi
```

Os testes offline usam fixtures de busca, watch page e masters HLS. O `go test ./...` cobre o parser do Miruro, as datas do AniList, o contrato do menu e os modelos da home e do detalhe. Os testes por pty exercitam teclado e mouse de verdade.

No Arch, isto confirma que o pacote continua dono dos arquivos:

```bash
pacman -Qkk ani-cli
```

## Estrutura

```text
cmd/anibr-home/      entrada da home e do detalhe
cmd/anibr-menu/      adaptador do ANI_CLI_MENU
internal/miruro/     busca, watch page, streams e legendas
internal/anilist/    datas de início da aba Novos
internal/store/      histórico e configuração
internal/ui/         modelos Bubble Tea, tema, menu, home e detalhe
src/anibr-menu.sh    protótipo fzf e oráculo do contrato
src/anibr-mpv        wrapper do mpv com extension_picky
src/anibr-celluloid  ponte opcional para o Celluloid no detalhe
src/anibr-genres     helper de gêneros
tests/               fixtures, contrato, player e testes por pty
docs/                notas do projeto em português
```

## Créditos

- [ani-cli](https://github.com/pystardust/ani-cli) faz o scraping do Miruro, o contrato dos menus e a reprodução.
- Miruro fornece o catálogo.
- AniList fornece as datas de início da aba Novos.
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) e [Lip Gloss](https://github.com/charmbracelet/lipgloss) sustentam a interface.

Parte do parsing do Miruro foi adaptada do ani-cli. O ani-cli é GPL-3.0, então o AniBr também é GPL-3.0.

## Contribuir

Abra uma issue antes de uma mudança grande. Rode `go test ./...` e os testes offline acima. Mantenha o `tests/contract.sh` passando. Não edite o `/usr/bin/ani-cli`; o wrapper existe para que atualizações do pacote não quebrem sua instalação.

## Licença

GPL-3.0. Veja [LICENSE](LICENSE).
