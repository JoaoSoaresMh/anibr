# Arquitetura: Ani-CLI

## O que é

O ani-cli é um único script POSIX (`/usr/bin/ani-cli`, 708 linhas) que encadeia scraping do Miruro, seleção via menu externo, resolução de mídia e reprodução via mpv. Não há módulos, classes ou API interna.

## Para que serve

Descrever as camadas reais para saber **onde** uma UI pode se acoplar sem tocar na lógica de scraping, e **o que** precisa ser reimplementado caso o acoplamento escolhido não baste.

## Onde está

- Script instalado: `/usr/bin/ani-cli`
- Fonte upstream: `.upstream/ani-cli/ani-cli` (clone raso, master `90238a8`)
- Definição das funções: linhas 9–472
- Bloco principal: linhas 474–707
- Man page: `/usr/share/man/man1/ani-cli.1`

## Do que depende

- `curl` ou `curl-impersonate` (Cloudflare) — [[Modulo Camada Miruro]]
- `fzf` (ou menu externo) — [[Modulo Menu e Contrato de UI]]
- `mpv`/`vlc`/`yt-dlp`/`ffmpeg` — [[Modulo Reproducao e Download]]
- Site `miruro.cx` e API `animeschedule.net` — [[Modulo Camada Miruro]]
- Estado em disco `~/.local/state/ani-cli/ani-hsts` — [[Modulo Historico]]

## Quem depende dele

- [[Fluxo Busca e Selecao]]
- [[Fluxo Reproducao]]
- [[Fluxo Download]]
- [[Plano de Implementacao]]

---

## Diagrama da Arquitetura Real

```mermaid
graph TD
  subgraph CLI["Camada CLI (475-610)"]
    A[parse de argumentos] --> B[env ANI_CLI_*]
    B --> C[checagem de dependências]
  end

  subgraph UI["Camada UI (9-36)"]
    M[menu] --> N[nth]
  end

  subgraph DATA["Camada de dados (143-266)"]
    D1[miruro_curl] --> D2[miruro_search]
    D1 --> D3[miruro_episodes]
    D1 --> D4[miruro_media]
    D4 --> D5[miruro_m3u8]
  end

  subgraph PLAY["Camada de mídia (267-444)"]
    P1[select_quality] --> P2[get_video_link]
    P2 --> P3[play_episode]
  end

  subgraph STATE["Camada de estado (339-372)"]
    S1[process_hist_entry]
    S2[update_history]
  end

  C --> N
  N --> D2
  D2 --> N
  N --> D3
  D3 --> N
  N --> P1
  S2 --> S1
  S1 --> D2
  P3 --> S2
  P3 --> M
```

## Como funciona

### 1. Camada CLI

`menu_program`, `quality`, `mode`, `source` e afins vêm de variáveis de ambiente e são sobrescritos pelos argumentos (linhas 522–590). É aqui que a UI externa é escolhida (`ANI_CLI_MENU`) e que o TTY é detectado: **se stdin não for terminal, o script troca o menu por `dmenu`/`rofi`** (linhas 510–513).

### 2. Camada UI

`menu()` (linha 9) é o único ponto de contato com o usuário. `nth()` (linha 19) normaliza as listas antes de chamar o menu e converte a seleção de volta em dados. Todo o resto do script consome `nth`, nunca `fzf` diretamente. Ver [[Contrato do Menu]].

### 3. Camada de dados

Tudo é HTTP com regex/sed. `miruro_search` devolve `id<TAB>titulo`; `miruro_episodes` devolve números; `miruro_media` devolve linhas `qualidade servidor >url|referer|origin|hls|audio|sub`. Nenhuma tipagem, nenhum JSON de verdade — a UI não deve depender desse formato.

### 4. Camada de mídia

`select_quality` escolhe uma linha de `links`; `get_video_link` monta `video_link`, `refr`, `origin`, `hls`, `audio_link`, `sub_link`; `play_episode` monta o comando do player. O menu pós-episódio (`next/replay/previous/select/change_quality/quit`) roda em loop no fim do script.

### 5. Camada de estado

Histórico é um TSV com `episodio`, `al:<anilist_id>` e `titulo`. Como o Miruro pode mudar o ID do provedor, `process_hist_entry` re-resolve via `miruro_search` antes de continuar.

## O que pode quebrar se for alterado

1. **UI ignorada silenciosamente**: qualquer execução cujo stdin não seja TTY cai em `dmenu`/`rofi` (linhas 510–513); wrappers que redirecionam stdin perdem a UI customizada.
2. **Menu quebrado em cascata**: mudar a saída de `menu()` sem respeitar o formato de `nth()` (linha 26) faz seleção de anime, episódio, qualidade e pós-play falharem juntas.
3. **IDs incompatíveis com histórico**: alterar `miruro_search` sem manter `anilist:show:mal` quebra `process_hist_entry` (linha 339) e o `-c`.
4. **Cloudflare**: trocar `curl_exe` por `curl` puro reintroduz 403 em `miruro_curl` (linha 152).
5. **Auto-update sobrescrevendo pacote**: `ani-cli -U` aplica patch em `$0` (linha 110); em `/usr/bin` isso corrompe o arquivo gerenciado pelo pacman.

## Arquivos Relacionados

- `/usr/bin/ani-cli` — [[Arquitetura do Ani-CLI]]
- `.upstream/ani-cli/ani-cli` — fonte de referência
- `.upstream/ani-cli/hacking.md` — visão do upstream sobre scraping
- `.upstream/ani-cli/CONTRIBUTING.md` — shellcheck/shfmt e política de PR
