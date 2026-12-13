# Glossário — PKD

## Score de Similaridade (Similarity Score)

Valor numérico float entre 0 e 1 que representa o grau de similaridade semântica entre dois itens, calculado como **cosine similarity** entre vetores de embedding Gemini. Dois pisos distintos usam essa métrica:

- `semanticSimThreshold = 0.60` — arestas semânticas no Graph View (documento ↔ documento).
- `semanticQueryFloor = 0.30` — perna semântica da busca híbrida (query ↔ documento). Baixo de propósito: quem decide o peso final de cada resultado é a fusão RRF por posição de rank, não este corte.

O score não é exibido na interface. `TreeNode.svelte` nunca renderizou o badge de
faixas de cor previsto em ADR-001, e o campo `score` da resposta de
`GET /api/tree` foi removido por ser peso morto no wire. Para observar a
grandeza que `semanticSimThreshold` controla, use a densidade de arestas do
Graph View.

## Embedding

Representação vetorial de um texto gerada por um modelo Gemini de embedding.
Documentos são re-embutidos quando seu conteúdo **ou o modelo** muda
(`EmbedStaleDocs`, cujo hash cobre os dois). Armazenados na tabela
`document_embeddings` como bytes little-endian de float32, 3072 dimensões.
Vetores de modelos diferentes vivem em espaços latentes distintos e não são
comparáveis entre si — trocar o modelo exige re-embedar todo o corpus.

## Prefixo de Task (Task Prefix)

Instrução de tarefa embutida no próprio texto enviado ao `gemini-embedding-2`,
que substitui o parâmetro `taskType` (deprecado nesse modelo). Duas famílias:

- **Assimétrica** — query e documento recebem formatos *diferentes*: a query vira
  `task: search result | query: {q}`, o documento vira `title: {t} | text: {b}`.
  É o caso da **Busca Híbrida**.
- **Simétrica** — os dois lados recebem o *mesmo* formato. É o caso natural das
  arestas do **Graph View** (documento ↔ documento).

O PKD guarda **um** vetor por documento, formatado para o caso assimétrico; o
Graph View reusa esse vetor. Ver ADR-004. Para `gemini-embedding-001` nenhum
prefixo é aplicado, preservando o formato histórico `{título}\n{corpo}`.

## Busca Híbrida (Hybrid Search)

Modo único de busca de `GET /api/tree?q=…`: roda sempre o recuperador léxico e o semântico e funde os dois rankings por **RRF**. Substituiu o antigo `mode=semantic` / `mode` ausente (busca léxica) — não existe mais seleção manual de modo. Ver ADR-002.

## RRF (Reciprocal Rank Fusion)

Algoritmo de fusão de rankings: cada item recebe `1 / (k + rank)` de cada lista em que aparece (rank 1-indexado), somado entre listas; ordenação final por score descendente, empate por ID ascendente para determinismo. PKD usa `k = 60` (`store.FuseRRF`). Um item ausente de uma lista simplesmente não recebe contribuição dela — não há erro nem penalidade especial, o que faz a fusão degradar automaticamente para a ordem da lista restante quando a outra está vazia.

## Busca Semântica (Semantic Search)

Perna semântica da busca híbrida: encontra documentos por significado, não por correspondência de palavras-chave, via `SemanticSearchDocIDs`. Limitada a `semanticQueryTopK = 100` resultados acima do piso `semanticQueryFloor = 0.30`. Sem `GEMINI_API_KEY`, retorna lista vazia (não erro) e a fusão RRF degrada para busca puramente léxica.

## Busca Léxica (Lexical Search)

Perna léxica da busca híbrida, via `LexicalDocIDs`: FTS5 (até 100 candidatos, melhor match primeiro) sempre seguido de `LIKE` sobre título/corpo/título de link externo — não é fallback condicional, os dois rodam e são deduplicados e concatenados. Cobre `document_urls.title`, que o índice FTS5 não indexa. Não depende de `GEMINI_API_KEY`.

## Flat List (Lista Plana)

Modo de exibição de resultados sem hierarquia pai-filho, usado por `GET /api/tree?q=…` (busca híbrida) para preservar a ordem do rank fundido. Contrasta com a árvore hierárquica usada na navegação normal (sem `q`).

## Cosine Similarity

Medida de similaridade entre dois vetores não-nulos. Calculada como o produto escalar (dot product) dos vetores normalizados. Range: [0, 1] para vetores de embedding normalizados por L2.

## SemanticHit

Tipo interno Go (`store.SemanticHit`) que associa um `DocID int64` ao seu `Score float32` (cosseno). Retornado por `SemanticSearchDocIDs` — é a entrada da perna semântica na fusão RRF, não o resultado final da busca. A fusão consome apenas a *ordem* dos hits, então `Score` hoje é escrito e nunca lido; permanece como ponto de extensão caso a exibição de score volte.

## Modelo de Embedding (Embedding Model)

Modelo Gemini que converte texto em vetor. Fixo na constante
`store.EmbedModelName` — **não** é configurável pelo administrador (ADR-004).
Trocá-lo invalida todo o corpus de vetores, porque espaços latentes de modelos
diferentes não são comparáveis. Não confundir com o **Modelo de Chat**.

## Modelo de Chat (Chat Model)

Modelo Gemini que **gera texto** de resposta no Chat, escolhido pelo
administrador em Administração → Preferências e persistido na chave
`chat.model` da tabela `settings`. A lista oferecida é uma whitelist compilada,
não a listagem viva da API do Gemini. Trocá-lo não invalida nada: afeta apenas
a próxima resposta gerada. É o único modelo configurável do PKD.

## Chat

Interface de conversa (rota `#/chat`) que responde perguntas **com base nos
documentos do PKD**, não com o conhecimento geral do modelo. Recupera
documentos pela **Busca Híbrida** já existente e envia o corpo completo dos
melhores ao **Modelo de Chat**. A conversa é efêmera: vive no componente e
morre ao trocar de rota ou recarregar; o que sobrevive é o que o usuário
salvar como documento. Ver ADR-006.

## Documentos Consultados (Consulted Documents)

Lista de documentos que o backend efetivamente enviou ao prompt de uma
resposta do **Chat**, devolvida pelo servidor junto da resposta. É a fonte de
verdade da atribuição: por vir do servidor e não do modelo, não pode ser
alucinada. Citação inline no texto da resposta é conveniência, nunca a única
trilha de rastreabilidade.

## Piso de Relevância do Chat (Chat Relevance Floor)

Constante `chatRelevanceFloor` (~0.50): similaridade mínima que o melhor
candidato semântico precisa atingir para que o **Chat** chame o modelo. Abaixo
dela o backend responde "nada relevante encontrado" sem gastar uma chamada.
Existe porque a Busca Híbrida sempre devolve algo — o `LIKE` casa qualquer
substring e `semanticQueryFloor` é 0.30 — e responder sobre oito documentos
irrelevantes produz resposta alucinada com fontes decorativas. É deliberadamente
**separado** de `semanticQueryFloor`: subir o piso da busca para consertar o
Chat degradaria a busca.

## Memória (Memory)

Documento que registra um evento no tempo (um almoço, uma entrega, um evento de
saúde). É um **Documento** com tipo próprio, não uma entidade separada: tem
busca, embedding, Chat, tags, anexos e links iguais aos de qualquer Documento.
Não aparece na árvore normal; aparece somente na árvore da **Memória
Cronológica**, posicionada pela sua **Data da Memória**. Não tem pai nem
filhos: associação com Documentos é só por link, e nenhum dos dois muda de árvore.

## Memória Cronológica (MC)

O conjunto de todas as **Memórias**, organizado por ano, mês e dia.

## Data da Memória (Memory Date)

Momento em que o evento de uma **Memória** aconteceu, conforme o relato. Só o
ano é obrigatório; mês, dia, hora, minuto ou **Período** entram quando
conhecidos, nunca inventados (hora ou Período exigem dia). É
diferente da data de criação, que o sistema registra no momento em que o
Documento é criado. Exemplo: relato feito em 24/09 sobre "ontem, no almoço"
→ Data da Memória 23/09, hora do almoço; data de criação 24/09.
Marca o **início** do evento: em uma Memória com **Duração**, a hora ou o
Período dizem quando ela começou. Sem hora nem Período, a Memória ocupa o dia
sem momento definido: hora desconhecida ou evento do dia inteiro.
_Evitar_: data do registro, data associada (para Memórias).

## Duração (Duration)

Quantos dias uma **Memória** abrange, contando o dia de início: uma viagem de
30/12 a 03/01 tem Duração de 5 dias. Só existe quando a **Data da Memória** tem
dia. Ausente significa um dia só. Não altera o **ID de Memória**, que projeta
apenas o início.
_Evitar_: período (neste sentido), intervalo, dias.

## Período (Period)

Parte nomeada do dia usada como **Data da Memória** quando a hora exata não é
conhecida: madrugada (00–06h), manhã (06–12h), tarde (12–18h), noite (18–24h),
almoço (12–15h), lanche (16–18h), jantar (18–21h). Períodos podem se sobrepor;
cada um é identificado pela sua hora de início.
_Evitar_: bucket, turno.

## ID de Memória (Memory ID)

Identificador público e legível de uma **Memória**, como
`MEM-2026-09-23T12-7QF3K9`: prefixo fixo `MEM`, a **Data da Memória** na
precisão conhecida e um sufixo aleatório. Congelado na criação — não muda se a
data for corrigida (ADR-007). É rótulo de indexação; links internos usam o ID
numérico do Documento.
_Evitar_: código, slug, número da memória.

## Nota (Note)

Texto curto, de formatação simples, para guardar uma informação rápida (um
endereço, um contato, uma lista). É um **Documento** com tipo próprio, não uma
entidade separada: tem busca, embedding, Chat, Graph View, tags, anexos e
links iguais aos de qualquer Documento. Não tem pai nem filhos e não aparece
na árvore normal; aparece somente no **Mural de Notas**. Uma Nota pode ser
convertida em Documento ou em **Memória** (neste caso, com **Data da Memória**
de, no mínimo, o ano).
_Evitar_: anotação, lembrete.

## Mural de Notas (Notes Board)

Tela da coluna central que mostra todas as **Notas** como cards, em ordem
cronológica. O cabeçalho "NOTAS" da sidebar leva a ela. É o único lugar onde
as Notas são listadas.
_Evitar_: Notas (para a tela), painel, grade, lista de notas.

## Link no corpo (Body Link)

URL escrita no texto do corpo de um **Documento**, **Nota** ou **Memória**,
mostrada em azul e clicável. Diferente dos **Links externos** (coluna das
Associações) e do **DocLink** (link interno `[[…]]`). O comportamento é o
mesmo no PKD e no pkdMobile.
_Evitar_: link externo (neste sentido), hyperlink.

## app Notas

Ferramenta separada, de origem das **Notas** migradas para o PKD. Não é parte
do PKD. Migrada e desligada em produção em 2026-09-26; o repositório será
arquivado.
_Evitar_: "notas" sozinho quando o sentido for a ferramenta.
