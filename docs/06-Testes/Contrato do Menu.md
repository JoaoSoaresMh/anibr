# Contrato do Menu

## O que é

Especificação do protocolo entre o ani-cli e o programa definido em `ANI_CLI_MENU`: argumentos, stdin, stdout, seleção múltipla, modo texto e códigos de saída.

## Para que serve

É a especificação que o `anibr-menu` deve cumprir. Qualquer implementação que a respeite funciona em todas as telas sem alterar o script.

## Onde está

- Emissor: `/usr/bin/ani-cli` linhas 9–35 (`menu`, `nth`)
- Consumidores: linhas 629–650, 652, 680, 694
- Implementações: `bin/anibr-menu` (TUI Go, principal) — [[Modulo UI TUI]] — e `src/anibr-menu.sh` (protótipo fzf, fallback) — [[Modulo UI Prototipo]]

## Do que depende

- [[Modulo Menu e Contrato de UI]]
- [[Modulo CLI e Configuracao]] — `ANI_CLI_MENU`, `ANI_CLI_MENU_FLAGS`
- [[Fluxo Busca e Selecao]]

## Quem depende dele

- [[Plano de Implementacao]] — Fase 1
- [[Plano de Testes]] — fixtures derivadas daqui
- [[ADR-001 UI Externa via ANI_CLI_MENU]]

---

## Como funciona

### 1. Invocação

```text
anibr-menu [flags extras...] "<prompt>"
```

- O **último argumento** é sempre o prompt (ex.: `"Select anime: "`).
- Os anteriores vêm de `ANI_CLI_MENU_FLAGS`, divididos por espaço.
- Os itens chegam no **stdin**, uma linha por item.

### 2. Saída esperada por tela

| Tela | stdin | stdout esperado |
|---|---|---|
| Busca | vazio | query digitada |
| Animes | `N título` | a linha escolhida, idêntica |
| Episódios | `1`, `2`, … | um número ou intervalo (uma linha por item) |
| Qualidade | `1080p`, `720p`, … | a linha escolhida |
| Pós-play | `next`, `replay`, … | exatamente uma das linhas |

### 3. Cancelamento

Sair sem seleção deve produzir stdout vazio e código 0 (ou 1). O `nth` trata vazio como falha (`return 1`), e cada chamador exibe a mensagem adequada. Evite sair com código > 1 sem mensagem: o script não diferencia.

### 4. Intervalos

Para episódios, o `nth` aceita várias linhas:

```bash
_line_start=$(printf "%s" "$_line" | head -n 1)
_line_end=$(printf "%s" "$_line" | tail -n 1)
sed -n "/^${_line_start}$/,/^${_line_end}$/p"
```

Regras: imprimir em ordem crescente, uma linha por item, **sem** texto extra. Selecionar `3` e `7` toca 3–7. A TUI ordena as marcas pela posição na lista original, mesmo que o usuário clique fora de ordem.

### 5. Nada além do dado

O retorno passa por `cut -d " " -f 1` (linha 26). Portanto:

- Não imprima prefixos (`> `, `✔ `), cores, nem o prompt.
- Não imprima o ID se ele não estava na linha.
- Preserve TABs e espaços internos da linha recebida.

### 6. Modo texto (stdin vazio)

Com `menu_program != fzf`, a busca é coletada por `query=$(: | menu "Search anime: " ...)` (linha 634). O programa precisa detectar stdin vazio e abrir entrada de texto. A TUI lê de `/dev/tty` (ou de `ANIBR_MENU_TEXT_SOURCE`, nos testes); o protótipo usa `read`.

### 7. TTY e fallback

Se o **stdin do ani-cli** não for terminal, o script substitui o menu por `dmenu`/`rofi` antes de ler os argumentos (linhas 510–513). Isso é diferente do stdin do menu, que quase sempre é um pipe com os itens. O wrapper não deve redirecionar o stdin do ani-cli.

Como o menu recebe dados pelo stdin e a seleção sai pelo stdout, uma TUI interativa precisa de um terceiro canal: a implementação em Go lê os itens do stdin, abre `/dev/tty` para desenhar e ler teclas e só escreve no stdout a seleção final. Ver [[ADR-003 TUI em Go com UI no tty]].

### 8. Flags extras

Chegam como argumentos; uma implementação pode ignorá-las ou mapeá-las para o próprio tema. Nunca as interprete como parte do prompt.

### 9. Esqueleto de referência (TUI Go)

```go
items, _ := menu.ReadItems(os.Stdin)          // stdin = dados
tty, _ := os.OpenFile("/dev/tty", os.O_RDWR, 0)
p := tea.NewProgram(ui.New(inv, items), tea.WithInput(tty), tea.WithOutput(tty))
final, _ := p.Run()                            // stdout intocado
menu.EmitSelection(os.Stdout, final.(ui.Model).Result())
```

### 10. Estabilidade

O contrato depende de `menu()` e `nth()`. Mudanças de versão devem ser revalidadas por [[Plano de Testes]] antes de qualquer correção. Se o upstream documentar o hook, esta nota passa a citar a documentação oficial.

## O que pode quebrar se for alterado

1. **Linha decorada**: qualquer sufixo/prefixo quebra `cut -d " " -f 1` e gera "Invalid episode selection".
2. **Prompt tratado como flag**: ler `$1` em vez do último argumento exibe o prompt errado ou falha.
3. **Modo texto ausente**: sem tratar stdin vazio, a busca nunca recebe query e o script sai com código 1.
4. **Stdout poluído**: logs em stdout (em vez de stderr) viram "seleção" e o script tenta abrir um episódio inválido.
5. **Range fora de ordem**: seleção múltipla desordenada produz `sed` vazio e "Out of range".

## Arquivos Relacionados

- `/usr/bin/ani-cli` — [[Modulo Menu e Contrato de UI]]
- `docs/06-Testes/Plano de Testes.md` — [[Plano de Testes]]
- `bin/anibr-menu` / `src/anibr-menu.sh` — [[Modulo UI TUI]] e [[Modulo UI Prototipo]]
