# Fluxo: Busca e Selecao

## O que é

A jornada padrão: query digitada → lista de animes → escolha → lista de episódios → episódio escolhido.

## Para que serve

É o fluxo que a nova UI mais controla, porque cada etapa passa por `menu()`/`nth()`. Entender a ordem exata evita menus fora de sincronia.

## Onde está

- `/usr/bin/ani-cli` linhas 611–667 (bloco `search`/`history`/`nextep`)
- `/usr/bin/ani-cli` linhas 629–650 (query e resultados)
- `/usr/bin/ani-cli` linhas 651–653 (episódios)

## Do que depende

- [[Modulo CLI e Configuracao]] — `query`, `index`, `exact_match`, `source`
- [[Modulo Camada Miruro]] — `miruro_search`, `miruro_episodes`
- [[Modulo Menu e Contrato de UI]] — menus de busca, anime e episódio
- [[Modulo Historico]] — quando `source=history`

## Quem depende dele

- [[Fluxo Reproducao]] — recebe `anime_id`, `anime_title`, `ep_list`, `ep_no`
- [[Contrato do Menu]] — protocolo usado em cada etapa
- [[Arquitetura do Ani-CLI]] — caminho principal

---

## Diagrama de Sequencia

```mermaid
sequenceDiagram
  autonumber
  actor U as Usuário
  participant S as ani-cli
  participant M as menu (ANI_CLI_MENU)
  participant W as miruro.cx

  U->>S: ani-cli "naruto"
  S->>M: prompt vazio (stdin vazio) "Search anime:"
  M-->>S: query digitada
  S->>W: GET /search?q=naruto
  W-->>S: HTML/JS com items:[...]
  S->>S: miruro_search → id<TAB>título
  S->>M: lista "N título"
  M-->>S: linha escolhida
  S->>W: GET /watch/<show>/x?ep=1
  W-->>S: HTML/JS com number:...
  S->>S: miruro_episodes
  S->>M: lista de episódios
  M-->>S: episódio(s)
```

## Detalhamento das Etapas

1. **Query**: com `menu_program=fzf`, o script usa `read` direto (linha 631); com menu custom, usa `$( : | menu "Search anime: " )` (linha 634). Stdin vazio é o sinal de "modo texto".
2. **Codificação**: espaços viram `+` e `user_query` preserva o texto original (linhas 644–645).
3. **Busca**: `miruro_search` pode falhar por rede/Cloudflare — o script aborta com `exit 1`.
4. **Resultados**: `nl -w 2` numera, `nth` mostra `N título` e devolve `id<TAB>título`; `-S N` pula o menu.
5. **Match exato**: com `ANI_CLI_EXACT=1`, filtra por título normalizado antes do menu.
6. **Episódios**: `miruro_episodes` lista números; `nth` aceita um ou um intervalo.
7. **Saída**: `anime_id`, `anime_title`, `ep_list`, `ep_no` alimentam o [[Fluxo Reproducao]].

O wrapper também oferece entrada por gênero: `anibr --genre` resolve a lista via Miruro antes de cair neste mesmo fluxo, com `ANI_CLI_EXACT=1 -S 1`, então `anime_id`, `ep_list` e `ep_no` seguem idênticos. Ver [[Modulo Generos]].

## O que pode quebrar se for alterado

1. **Menu de texto confundido com lista**: um `anibr-menu` que sempre espera seleção quebra a etapa 1, porque ali o stdin chega vazio.
2. **Numeração divergente**: se a UI reordena ou renumera resultados, o `-S N` passa a apontar para outro anime.
3. **Índice fora da lista**: `-S` maior que o número de resultados produz `Invalid anime selection` (linha 656).
4. **Falha de rede no meio**: erro em `miruro_episodes` encerra com `exit 1` sem voltar ao menu de animes.
5. **Título com TAB**: um título contendo TAB quebra o `cut -f` de `nth` e a seleção devolve o anime errado.
6. **Entrada sem episódios**: `miruro_episodes` vazio → `nth` devolve 1 → `Invalid episode selection`. A entrada existe na busca, mas a temporada não tem episódios no Miruro; escolher outra resolve.

## Arquivos Relacionados

- `/usr/bin/ani-cli` — [[Fluxo Busca e Selecao]]
- `docs/02-Modulos/Modulo Menu e Contrato de UI.md` — [[Modulo Menu e Contrato de UI]]
- `docs/06-Testes/Contrato do Menu.md` — fixtures desta jornada
