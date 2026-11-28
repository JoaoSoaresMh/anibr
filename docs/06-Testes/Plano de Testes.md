# Plano de Testes

## O que é

Estratégia de verificação da UI sem depender de vídeo real: fixtures do contrato, player falso, teste de fumaça e checklist pós-atualização.

## Para que serve

Provar que o `ani-menu` continua compatível depois de cada `paru -Syu`, sem abrir episódios nem gastar banda.

## Onde está

- `tests/fixtures/` (a criar)
- `tests/contract.sh` (a criar)
- `tests/smoke.sh` (a criar)
- Player falso em `tests/bin/mpv`

## Do que depende

- [[Contrato do Menu]]
- [[Plano de Implementacao]]
- `curl-impersonate` e rede para o teste de fumaça real

## Quem depende dele

- [[ADR-002 Sem Fork e Atualizacao por Pacote]]
- [[Mapa de Arquivos]]

---

## Como funciona

### 1. Testes de contrato (offline)

Para cada fixture, executar o menu com stdin redirecionado e verificar stdout:

| Fixture | Entrada | Verificação |
|---|---|---|
| `search-empty.stdin` | vazio + arg `Search anime:` | menu entra em modo texto; teste envia `naruto` |
| `anime-list.stdin` | `1 Naruto` etc. | devolve a linha escolhida sem decoração |
| `episodes.stdin` | `1`…`12` | seleção única e intervalo 3–7 |
| `quality.stdin` | `1080p`, `720p` | devolve valor existente |
| `postplay.stdin` | `next`…`quit` | devolve exatamente uma ação |

Asserções mínimas:
- stdout contém apenas linhas presentes no stdin (exceto modo texto);
- nenhuma linha vazia no meio;
- exit code 0 em seleção, 0/1 em cancelamento;
- nada é escrito em stdout durante a renderização.

### 2. Teste de fumaça (com rede, sem vídeo)

1. Criar `tests/bin/mpv` que imprime os argumentos e sai 0.
2. Rodar com `PATH=tests/bin:$PATH` e `ANI_CLI_PLAYER=mpv`.
3. Executar `ani -S 1 -e 1 "naruto"`.
4. Critérios: aparece `miruro links fetched`, `Playing episode 1`, e o player falso recebe URL com `--referrer` e `--force-media-title`.
5. Encerrar com `quit` no menu pós-play.

### 3. Teste de fallback

- Rodar `ani-cli` com `stdin` não-TTY e confirmar que `dmenu`/`rofi` assumem (limitação conhecida).
- Rodar sem `~/.local/bin` no PATH e confirmar mensagem clara de "Program not found".

### 4. Checklist pós-atualização

1. `pacman -Q ani-cli` — comparar com a versão testada.
2. `diff /usr/bin/ani-cli .upstream/ani-cli/ani-cli` — ver o que mudou.
3. Reexecutar contrato e fumaça.
4. Atualizar [[Contrato do Menu]] se `menu()`/`nth()` mudarem.
5. Registrar a versão validada em [[Plano de Implementacao]].

### 5. Resultado da Fase 1A (28/11/2026)

```bash
tests/contract.sh        # 9 verificações offline — OK
tests/smoke.sh naruto    # 5 verificações com rede — OK
ani -V                   # 5.2.0
pacman -Qkk ani-cli      # pacote íntegro
```

Cobertura real: linha completa de anime, episódio isolado, qualidade, pós-play, título com espaços, prompt fora do stdout, modo texto, cancelamento, fontes resolvidas, player chamado com URL/título/referrer e menu pós-play aberto.

### 6. Testes que não faremos agora

- Reprodução real contínua (depende de CDN e mpv).
- Download completo (banda/disco).
- Windows/macOS/Termux (fora do alvo: Arch + kitty + fish).

## O que pode quebrar se for alterado

1. **Fixture desatualizada**: se o formato de `nth` mudar e o teste não, o CI passa enquanto a UI real quebra.
2. **Player falso no PATH global**: exportar `tests/bin` na sessão faz downloads/plays reais usarem o falso.
3. **Teste de fumaça dependente de rede**: falha de Cloudflare é confundida com bug da UI; separe os dois resultados.
4. **stdout misturado**: logs de debug no stdout fazem o teste de contrato passar com lixo e o ani-cli falhar depois.
5. **Não testar cancelamento**: Esc/EOF é o caminho mais comum e o menos coberto.

## Arquivos Relacionados

- `docs/06-Testes/Contrato do Menu.md` — [[Contrato do Menu]]
- `docs/04-Mudancas/Plano de Implementacao.md` — [[Plano de Implementacao]]
- `tests/` (a criar) — [[Mapa de Arquivos]]
