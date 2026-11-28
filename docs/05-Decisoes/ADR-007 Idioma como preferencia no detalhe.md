# ADR-007: Idioma como preferência no detalhe

## Status

Aceita e implementada (Fase B).

## Contexto

O Miruro tem legendas em vários idiomas e, em algumas séries, áudio dublado em vários idiomas. Os labels da página são de legenda; o idioma do áudio está no master HLS (`#EXT-X-MEDIA`). Frieren oferece áudio PT; JJK e Naruto não (JJK tem JA/EN/DE).

O ani-cli filtra legendas em inglês e não escolhe o idioma do `--dub`. Filtrar o catálogo por idioma exigiria ler o watch page de cada resultado (24 requisições) e cachear.

## Decisão

- O chip “Idioma” da home é uma **preferência** (PT-BR > EN), não um filtro de catálogo.
- Ao abrir um título, o detalhe busca o watch page e os masters HLS, lista áudio/legenda disponíveis e aplica a preferência.
- Áudio: PT-BR se a fonte anunciar; senão **japonês original**. Legenda: PT-BR; senão inglês; senão desligada.
- A legenda é baixada com o referer do `ssub` e salva num temp com extensão detectada pelo conteúdo.
- A v1 não esconde títulos sem o idioma. Um filtro de catálogo pode entrar na Fase C, com cache.

## Consequências

### Positivas

- Home rápida: uma requisição por título aberto, não 24 por busca.
- Preferência explícita, fácil de trocar e de entender.
- Não promete idioma que o título não tem: o detalhe mostra o que existe.
- PT-BR funciona quando a fonte oferece (Frieren); legenda PT é mais comum.

### Negativas

- A lista inicial pode incluir títulos sem PT-BR; o usuário só descobre no detalhe.
- Descobrir áudio exige baixar um master por provedor; a tela mostra carregando.
- Nem toda série tem áudio PT; o padrão cai para o original japonês.
- Um filtro de catálogo fica para depois, se for desejado.

### Trade-offs aceitos

- Priorizar velocidade e simplicidade sobre esconder títulos indisponíveis.
- Preferência no detalhe em vez de 24 requisições por busca.

## Alternativas descartadas

1. **Filtro de catálogo na v1**: 24 watch pages por busca, lento e frágil.
2. **Só inglês, sem preferência**: não atende ao objetivo de facilitar PT-BR.
3. **Patch imediato no ani-cli**: rebase/fork; a preferência pode ser registrada agora e aplicada na Fase B.

## Arquivos Relacionados

- `docs/04-Mudancas/Plano da Interface Principal.md` — [[Plano da Interface Principal]]
- `docs/02-Modulos/Modulo Camada Miruro.md` — [[Modulo Camada Miruro]]
- `docs/02-Modulos/Modulo Detalhe.md` — [[Modulo Detalhe]]
- `docs/05-Decisoes/ADR-006 Home ANI CLI faseada.md` — [[ADR-006 Home ANI CLI faseada]]
