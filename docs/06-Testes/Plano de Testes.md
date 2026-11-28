# Plano de Testes

## O que é

Estratégia de verificação da UI sem depender de vídeo real: fixtures do contrato, player falso, teste de fumaça e checklist pós-atualização.

## Para que serve

Provar que o `anibr-menu` continua compatível depois de cada `paru -Syu`, sem abrir episódios nem gastar banda.

## Onde está

- `tests/fixtures/` — entradas reais de menu
- `tests/contract.sh` — contrato offline nas duas implementações
- `tests/smoke.sh` + `tests/bin/mpv` — fumaça com player falso
- `tests/e2e.py` — integração por pty (rede)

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

`tests/contract.sh` roda a mesma suíte contra `src/anibr-menu.sh` e `bin/anibr-menu` (quando compilado). Cada fixture entra via stdin com `--filter` e a saída é comparada:

| Fixture | Entrada | Verificação |
|---|---|---|
| `search.txt` | query `naruto` + stdin vazio | modo texto lê a query via `ANIBR_MENU_TEXT_SOURCE` |
| `anime-list.stdin` | `1 Naruto` etc. | devolve a linha escolhida sem decoração |
| `episodes.stdin` | `1`…`12` | devolve exatamente o episódio filtrado |
| `quality.stdin` | `1080p`, `720p` | devolve valor existente |
| `postplay.stdin` | `next`…`quit` | devolve exatamente uma ação |

Asserções mínimas:
- stdout contém apenas linhas presentes no stdin (exceto modo texto);
- nenhuma linha vazia no meio;
- exit code 0 em seleção, != 0 em cancelamento;
- nada é escrito em stdout durante a renderização.

### 2. Testes unitários (Go)

`go test ./...` cobre o que não precisa de terminal:

- `internal/menu`: detecção de tela, parse de `--filter`, leitura de itens com TAB/espaços, filtro com âncoras/negação/AND, emissão da seleção e modo texto.
- `internal/ui`: filtro incremental, escolha, cancelamento, navegação (`j/k/g/G`), marcas de episódios em ordem original, ajuda e renderização em largura normal/estreita.
- `tests/player.sh`: wrapper do mpv, flag `extension_picky=0` e exportação em `bin/anibr`.
- `tests/genres.sh`: lista, parser, normalização, encadeamento e conflito de flags.
- `internal/ui/home_test.go` + `detail_test.go` e `internal/anilist`: layout, mouse, ordenação, idiomas, datas e histórico.

### 3. Teste de fumaça (com rede, sem vídeo)

1. `tests/bin/mpv` registra os argumentos e sai 0.
2. Rodar com `PATH=tests/bin:$PATH` e `ANI_CLI_PLAYER=mpv`.
3. Executar `anibr -S 1 -e 1 "naruto"` — `-S 1` escolhe o primeiro anime sem abrir o menu, então o smoke valida o encanamento, não as telas (`-e 1-1` viraria range até o fim).
4. Critérios: aparece `miruro links fetched` e o player falso recebe URL com `--referrer` e `--force-media-title`.
5. Encerrar com `quit` no menu pós-play.

### 4. Teste de integração (pty + rede)

`tests/e2e.py [query]` abre um pty, roda `bin/anibr <query>` com o player falso e espera as telas da TUI:

1. `Animes` → `⏎` no primeiro resultado.
2. `Episódios` → `⏎` no episódio 1.
3. `Pós-episódio` → digita `quit` + `⏎`.
4. Verifica `rc=0`, stdout limpo e URL/título/referrer no player falso.

É o único teste que exercita teclado. Gênero, home e detalhe têm harness próprio: `tests/genre_e2e.py Sci-Fi`, `tests/home_e2e.py keys|mouse` e `tests/detail_e2e.py`. Sem rede, rode só os offline.

### 5. Checklist pós-atualização
1. `pacman -Q ani-cli` — comparar com a versão testada.
2. `diff /usr/bin/ani-cli .upstream/ani-cli/ani-cli` — ver o que mudou.
3. `go test ./... && go vet ./...`.
4. Reexecutar contrato, player, gêneros, home, detalhe, fumaça e (se possível) e2e.
5. Atualizar [[Contrato do Menu]] se `menu()`/`nth()` mudarem.
6. Registrar a versão validada em [[Plano de Implementacao]].

### 6. Resultado das Fases 1A–1D + A/B (28/11/2026)

```bash
go test ./... && go vet ./...   # OK
tests/contract.sh        # 2 implementações × 9 verificações — OK
tests/player.sh          # wrapper + exportação — OK
tests/genres.sh          # 12 verificações offline — OK
tests/smoke.sh naruto    # 5 verificações com rede — OK
tests/e2e.py naruto      # 3 telas + player + saída limpa — OK
mpv real (120 quadros)   # h264 + aac, sem 403 — OK
tests/genre_e2e.py + home_e2e.py + detail_e2e.py # pty — OK
pacman -Qkk ani-cli      # pacote íntegro
```

Cobertura real: linha completa de anime, episódio isolado, prompt fora do stdout, modo texto, cancelamento, player com URL/título/referrer, navegação, marcas, saída limpa, decodificação, home teclado/mouse, aba Novos com datas, detalhe, idiomas e legenda baixada.

### 7. Testes que não faremos agora
- Fora do escopo atual: reprodução contínua real, download completo, Windows/macOS/Termux e fallback `dmenu`/`rofi` (não instalados).

## O que pode quebrar se for alterado

1. **Fixture desatualizada**: se o formato de `nth` mudar e o teste não, o CI passa enquanto a UI real quebra.
2. **Player falso no PATH global**: exportar `tests/bin` na sessão faz downloads/plays reais usarem o falso.
3. **Teste de fumaça dependente de rede**: falha de Cloudflare é confundida com bug da UI; separe os dois resultados.
4. **stdout misturado**: logs de debug no stdout fazem o teste de contrato passar com lixo e o ani-cli falhar depois.
5. **Não testar cancelamento**: Esc/EOF é o caminho mais comum e o menos coberto.

## Arquivos Relacionados

- `docs/06-Testes/Contrato do Menu.md` — [[Contrato do Menu]]
- `docs/04-Mudancas/Plano de Implementacao.md` — [[Plano de Implementacao]]
- `tests/` — [[Mapa de Arquivos]]
