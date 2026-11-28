# ADR-007: Idioma como preferência no detalhe

## Status

Aceita (preferência na Fase A; reprodução na Fase B).

## Contexto

O Miruro expõe dublagem e legendas em vários idiomas (Jujutsu Kaisen tem dub em inglês, português, espanhol, francês, alemão, italiano, russo e árabe; legendas incluem português Brasil). O ani-cli filtra legendas em inglês e não escolhe o idioma do `--dub`.

Filtrar o catálogo por idioma exigiria ler o watch page de cada resultado (24 requisições) e cachear, deixando a home lenta e sujeita a rate limit. Escolher no detalhe custa 1 requisição.

## Decisão

- O chip “Idioma” da home é uma **preferência de reprodução** (PT-BR > EN), não um filtro de catálogo.
- Ao abrir um título, o detalhe busca o watch page, lista áudio/legenda disponíveis e aplica a preferência; se o idioma não existir, cai para inglês e avisa.
- A v1 não esconde títulos sem o idioma. Um filtro de catálogo pode entrar na Fase C, com cache e carregamento assíncrono.
- A reprodução em PT-BR depende do resolvedor próprio (Fase B) ou de patch/fork no ani-cli.

## Consequências

### Positivas

- Home rápida: uma requisição por título aberto, não 24 por busca.
- Preferência explícita, fácil de trocar e de entender.
- Não promete idioma que o título não tem: o detalhe mostra o que existe.

### Negativas

- A lista inicial pode incluir títulos sem PT-BR; o usuário só descobre no detalhe.
- A Fase A ainda toca no idioma do ani-cli (inglês), não na preferência.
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
- `docs/05-Decisoes/ADR-006 Home ANI CLI faseada.md` — [[ADR-006 Home ANI CLI faseada]]
