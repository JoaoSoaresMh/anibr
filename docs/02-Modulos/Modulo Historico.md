# Módulo: Historico

## O que é

A persistência de progresso do ani-cli: o arquivo TSV `~/.local/state/ani-cli/ani-hsts`, a gravação após cada episódio (`update_history`) e a re-resolução usada pelo `-c` (`process_hist_entry`).

## Para que serve

Permite continuar séries meses depois mesmo que o Miruro troque o ID do provedor. Guarda o episódio e o título, mas a chave lógica é o ID do AniList.

## Onde está

- `/usr/bin/ani-cli` linhas 339–353 (`process_hist_entry`)
- `/usr/bin/ani-cli` linhas 355–371 (`update_history`)
- `/usr/bin/ani-cli` linhas 515–518 (`hist_dir`, `histfile`)
- Estado real: `~/.local/state/ani-cli/ani-hsts`

## Do que depende

- [[Modulo Camada Miruro]] — `miruro_search` e `miruro_episodes` para re-resolver
- [[Modulo CLI e Configuracao]] — `ANI_CLI_HIST_DIR`
- [[Modulo Reproducao e Download]] — chama `update_history` depois do play

## Quem depende dele

- [[Fluxo Busca e Selecao]] — fonte `history` do `-c`
- [[Fluxo Reproducao]] — grava progresso
- [[Plano de Implementacao]] — UI de "continuar" pode ler o arquivo

---

## Como funciona

### 1. Formato do arquivo

Uma linha por série, campos separados por TAB:

```text
<episodio>	al:<anilist_id>	<titulo>
```

Exemplo real da máquina: `1	al:20	Naruto`.

### 2. Gravação (`update_history`, 355–371)

Normaliza o ID para `al:<anilist_id>` (remove prefixo de provedor antigo), reescreve o arquivo em `ani-hsts.new` descartando a entrada anterior da mesma série e acrescenta a nova; por fim `mv` atômico. Título tem `\n`/`\r` convertidos em espaço.

### 3. Continuação (`process_hist_entry`, 339–353)

Extrai o `anilist_id`, busca novamente por título (`miruro_search "$anime_title"`), encontra a linha cujo ID começa com esse AniList, obtém a lista atual de episódios e imprime `<novo_id>\t<titulo> - episode <proximo>`. Se não resolver, avisa e ignora a entrada.

### 4. Seleção no `-c` (611–627)

Lê o histórico, oferece a lista numerada via `nth "Select anime:"`, e usa o episódio salvo como ponto de partida.

## O que pode quebrar se for alterado

1. **Migração de ID**: assumir que o ID do provedor é estável quebra o `-c`; só o AniList (`al:<id>`) sobrevive a trocas de provedor.
2. **Escrita não atômica**: remover o `mv` de `ani-hsts.new` deixa o histórico corrompido se o processo morrer no meio.
3. **Título ambíguo**: `process_hist_entry` pega a primeira linha que casa com o AniList; títulos duplicados podem apontar para a série errada.
4. **Episódio ausente da lista atual**: se o episódio salvo saiu do ar, o menu de continuar não marca nada e o usuário recomeça.
5. **Permissão**: `hist_dir` é criado com `mkdir -p`, mas sem `$HOME` gravável o script falha silenciosamente no `update_history`.

## Arquivos Relacionados

- `/usr/bin/ani-cli` — [[Modulo Historico]]
- `~/.local/state/ani-cli/ani-hsts` — dado real desta máquina
- `docs/03-Fluxos/Fluxo Busca e Selecao.md` — [[Fluxo Busca e Selecao]]
