---
type: Guide
title: Manual do PKD
description: Referência de todos os recursos do PKD, com instruções de uso, APIs para agentes e modelo de dados.
tags: [manual, uso, api, pkd]
timestamp: 2026-12-27
---

# Manual do PKD

Referência completa dos recursos. Para uma visão geral e a instalação, veja o [README](../README.md).

## Funcionalidades

### Conteúdo e edição

| | |
|---|---|
| 📁 **Hierarquia ilimitada** | Documentos dentro de documentos, arrastar e soltar para reorganizar |
| ✏️ **Editor rico** | TipTap v3 — negrito, itálico, títulos, listas, código, citações, imagens inline |
| 📐 **Barra de ferramentas completa** | Tabelas, imagem por URL, alinhamento de parágrafo, destaque de texto com cor personalizável |
| 🖼️ **Redimensionamento de imagens** | Passe o mouse sobre uma imagem e arraste a alça (canto inferior direito) para redimensioná-la; largura persiste no documento |
| ⬇️⬆️ **Importar / Exportar Markdown** | Botão `⬇ .md` converte o documento para Markdown e baixa o arquivo; `⬆ .md` faz o caminho inverso — escolha um `.md` e o conteúdo é inserido na posição do cursor |
| 🧜 **Diagramas Mermaid colapsáveis** | Blocos de código com fences ` ```mermaid ` renderizam o diagrama e escondem o código-fonte por padrão; clique no diagrama ou no chip `</>` para alternar a exibição do código |
| 🎯 **Modo foco** | Botão de tela cheia abre o editor em uma janela separada, sem distrações; estado de conteúdo sincronizado ao fechar |
| 🔗 **Documentos relacionados** | Relacione documentos pelo painel "Documentos relacionados"; as relações são **simétricas** — ambos os documentos exibem a mesma lista de relacionados, sem distinção de direção |
| 🔗 **Links inline no editor** | Digite `[` no editor para abrir autocomplete de documentos internos; selecione para inserir um chip de link clicável diretamente no texto |
| 🔒 **Títulos únicos** | Títulos funcionam como identificadores de documentos — duplicatas são bloqueadas com diálogo informativo e botão para navegar ao documento existente |
| 📍 **Breadcrumb de hierarquia** | Ancestrais clicáveis exibidos abaixo do título no editor — navegue para qualquer nível da hierarquia com um clique |
| 📡 **Captura externa** | Envie links de outros apps via PWA share target; Open Graph extraído automaticamente |
| 🔍 **Busca híbrida (RRF)** | Campo de busca da árvore lateral funde ranking léxico (FTS5 + LIKE) e semântico (embeddings Gemini) por Reciprocal Rank Fusion; sem `GEMINI_API_KEY` degrada automaticamente para busca léxica, sem erro |
| 💬 **Chat com os documentos** | Ícone 💬 na topbar (rota `#/chat`) abre uma conversa fundamentada **apenas** no conteúdo do seu PKD: recupera os documentos pela mesma busca híbrida, envia os corpos completos ao Gemini e responde em streaming. Lista os **documentos consultados** servida pelo backend (não pelo modelo, portanto não alucinável), e quando nada relevante é encontrado diz isso em vez de inventar. Botão para salvar a conversa como documento. Requer `GEMINI_API_KEY`; sem ela o ícone fica desabilitado com tooltip |
| 📅 **Calendário** | Navegue pelos documentos pela data de criação |
| 🗓️ **Calendário de Memórias** | Navegue pelas Memórias pela Data da Memória; segue o filtro Ativos/Arquivados/Todos |
| 🕰️ **Histórico de versões** | Snapshot automático a cada save com dedup SHA-256 (saves idênticos não geram versão). Visualize, compare e restaure qualquer versão anterior via botão `⏱` na barra do documento. Retenção configurável (padrão 50 versões/documento) |
| ⭐ **Favoritar da barra** | Botão ⭐ na barra de ações do documento — alterna favorito sem precisar ir à sidebar |
| 🗓️ **Memória Cronológica** | Registre eventos no tempo (almoço, entrega, consulta) como **Memórias**, em árvore própria Ano → Mês → Dia no menu lateral. ID público estável `MEM-…`, API para agentes (Hermes). Ver [Memória Cronológica (MC)](#memória-cronológica-mc) |
| 📝 **Nota** | Texto curto e rápido (endereço, contato, lista) no **Mural de Notas**, fora da árvore normal, sem pai nem filhos. Conversível em Documento (arrastar para a árvore) ou Memória (arrastar para a MC). Ver [Nota](#nota) |

### Árvore lateral

| | |
|---|---|
| 🔎 **Filtro unificado** | Campo de busca na sidebar filtra a árvore em tempo real por título; pesquisa e navegação integradas em um único controle |
| 🎨 **Ícones Boxicons** | Cada documento tem um ícone Boxicons selecionável; pasta ganha ícone de pasta automaticamente ao receber filhos; folha volta ao ícone padrão ao ficar sem filhos |
| 🗂️ **Estado persistido** | Nós expandidos e colapsados na árvore são lembrados entre sessões |

### Associações por documento

Cada documento possui uma **área de associações** no rodapé, com três colunas:

| Coluna | Funcionalidade |
|---|---|
| 📄 **Documentos relacionados** | Relacione documentos com busca autocomplete; relações simétricas — ambos os documentos exibem a mesma lista |
| 📎 **Arquivos** | Imagens mostram thumbnail; PDFs, áudios e outros tipos exibem ícone. Clicar abre modal de visualização (lightbox, embed PDF, player de áudio/vídeo) |
| 🔗 **Links externos** | URLs com título opcional; verificação de validade no painel de administração |

### Sub-documentos

Quando um documento possui filhos diretos na hierarquia, eles são exibidos como **cards clicáveis** logo abaixo do conteúdo principal, antes da área de associações. Cada card mostra o ícone, o título e um preview do texto (até 160 caracteres). Clicar em um card navega diretamente para o sub-documento.

### Organização e visualização

| | |
|---|---|
| 🏷️ **Hashtags com autocomplete** | Marque documentos com tags; ao digitar, sugeridas as tags já existentes no sistema |
| 🎨 **Cores por tag** | Cada tag possui cor configurável; chips coloridos em toda a interface (sidebar e editor) |
| 🗂️ **Arquivamento** | Arquive documentos pelo ícone na barra; arquivar pai cascateia para todos os filhos recursivamente. Documentos arquivados são auto-trancados; desarquivar pai libera todos os filhos |
| 🕸️ **Graph View** | Grafo D3.js force-directed: nós de documentos, tags e hierarquia pai/filho. Toggle **Semântico** exibe arestas de similaridade (Gemini, roxo tracejado) e agrupa docs em **comunidades Louvain** — nós coloridos por comunidade, layout em clusters, filtro por comunidade na legenda. Toggles independentes; filtro de texto integrado |
| 🔗 **Links públicos** | Links de compartilhamento revogáveis, somente leitura |

### Administração

| | |
|---|---|
| 📊 **Dashboard** | Aba padrão da Administração: cards com totais de documentos, arquivos, links e tags ativos; cards de uso de disco (banco de dados, WAL, arquivos, total) |
| 💾 **Backup / Restore do banco** | Download do SQLite + restore com confirmação |
| 📦 **Backup / Restauração de anexos** | Backend local: ZIP síncrono. Backend S3: backup **assíncrono** que monta o ZIP no próprio bucket (sem usar disco da instância) e oferece URL pré-assinada (TTL 15 min). Restauração **cross-backend**: ZIP gerado em S3 pode ser restaurado em backend local e vice-versa. Manifesto interno usa SHA256 (dedup natural + verificação de integridade). Job tracking com progresso e contadores (gravados / mantidos / órfãos / hash inválido). |
| 🗑️ **Lixeira** | Documentos excluídos ficam em lixeira; restauráveis individualmente ou em lote |
| 🏷️ **Tags** | Renomear, editar cor, excluir ou mesclar tags globalmente; botão para remover tags órfãs |
| 📎 **Arquivos** | Grade com todos os anexos do sistema (thumbnail para imagens); botão "Verificar Órfãos" lista arquivos sem documento associado; seção "Imagens externas" lista documentos com imagens hospedadas fora do PKD e permite importá-las individualmente com um clique |
| 🔗 **Links externos** | Tabela de gerenciamento de todos os links externos; testa validade (HTTP HEAD) e permite excluir inválidos em lote |
| ☁️ **Armazenamento** | Migração de anexos entre armazenamento local e Amazon S3; teste de conexão, migração SHA256-verificada com progresso em tempo real; reconciliação S3↔DB e LOCAL↔DB (corrige `storage_location` sem mover arquivos); limpeza da origem com verificação de cópia no destino antes de apagar; backup/restauração assíncrona com streaming multipart e URL pré-assinada |
| 🧹 **Limpeza** | Executa `VACUUM` no banco de dados para recuperar espaço em disco |
| ⚙️ **Configurações** | Retenção de versões configurável (padrão 50/documento); painel de embeddings semânticos: status da chave Gemini, contagem de vetores, **seletor de modelo** Gemini (3 opções; persiste no DB, sobrepõe env var, dispara re-embed automático ao trocar) |

### Segurança

| | |
|---|---|
| 📧 **2FA por e-mail (login vinculado ao dispositivo)** | Opcional — habilitado com `SES_USERNAME`, `SES_PASSWORD`, `EMAIL_SENDER` e `EMAIL_2FA`. Dispositivos não reconhecidos recebem um código de 6 dígitos por e-mail após a senha mestra; uma vez validado, o dispositivo é lembrado permanentemente e não pede código de novo |
| 🛡️ **Proteção de documentos** | Ícone de escudo no editor criptografa o corpo do documento em repouso (AES-256-GCM). Título, ícone e tags continuam visíveis na árvore; o conteúdo some da busca e dos embeddings semânticos enquanto protegido. Abrir exige um código por e-mail; a sessão do servidor mantém o documento decifrado até o logout ou reinício do servidor |

### Interface

| | |
|---|---|
| 🌙 **Tema claro / escuro** | Alternância persistida no `localStorage` |
| 📱 **Mobile master-detail** | Em telas ≤ 640px: tela-lista (topbar 2 linhas, busca larga, árvore inteira) e tela-detalhe (botão ← para voltar). Sem drawer hambúrguer. Desktop (≥ 641px) inalterado |
| 📲 **PWA** | Instalável como app; share target no celular; offline somente leitura |
| ↩️ **Histórico de navegação** | Botões ← / → na barra superior (desktop) e atalhos Alt+← / Alt+→ navegam pelo histórico de documentos visitados na sessão |
| 🔄 **Sessão persistente** | Login lembrado por até 30 dias de inatividade; último documento aberto restaurado automaticamente ao retornar à ferramenta |

### API para agentes (Hermes)

O Hermes cria os três tipos de conteúdo com Bearer `PKD_IMPORT_TOKEN`, sem sessão de login. Uma Skill única cobre os três: prompt em [`docs/promptHermes.md`](promptHermes.md).

| Tipo | Rotas com Bearer |
|---|---|
| Documento | `POST /api/documents` — `{title, content (HTML), tags?, attachments? (base64, [ADR-003](adr/003-import-de-anexos-do-notas.md)), parent_id?, idempotency_key?}` → 201 (200 se a `idempotency_key` já existe). Sem `parent_id`, o Documento fica na raiz. Sem tag automática. Só criação |
| Nota | `POST`, `GET`, `PATCH /api/notes` (ver [Nota](#nota)) |
| Memória | `POST`, `GET`, `PATCH /api/memories` (ver [Memória Cronológica](#memória-cronológica-mc)) |
| Anexo | `GET /api/attachments/{id}` — só anexos de Notas e Memórias; anexo de Documento → 404, de item cifrado → 403 |

Sem `PKD_IMPORT_TOKEN`, essas rotas aceitam só a sessão de login. O antigo `POST /api/import` (app Notas) foi removido.

### Memória Cronológica (MC)

Memórias registram eventos no tempo (um almoço, uma entrega, um evento de saúde). Cada Memória é um documento com busca, embeddings, Chat, tags, anexos e links, mas vive **somente** na árvore da MC do menu lateral (Ano → Mês → Dia), posicionada pela **Data da Memória** — nunca na árvore normal, sem pai nem filhos. Termos em [`docs/adr/glossary.md`](adr/glossary.md); ID público em [ADR-007](adr/007-id-publico-de-memoria.md).

- **Data da Memória**: só o ano é obrigatório; mês, dia e hora exata **ou** Período (madrugada, manhã, almoço, tarde, lanche, jantar, noite) entram quando conhecidos
- **Duração**: uma Memória com dia definido pode durar de 2 a 366 dias; a Data da Memória marca o início
- **Árvore da MC**: bloco próprio no menu lateral, entre a árvore de documentos e "+ Novo documento", recolhível. Anos, meses e dias do **mais recente para o mais antigo**; dentro do dia: sem hora → início do dia → Período mais longo → hora exata → criação
- **Criar pela interface**: "+ Nova Memória" abre um diálogo com Ano e Mês de hoje e o Dia vazio. No editor, o controle **Data da Memória** substitui a Data Associada e o ID tem botão Copiar. Ícone padrão `bx-calendar-event`
- **Sem hierarquia**: Memória não tem pai nem filhos (bloqueado no backend e na interface); associe por link. Memórias entram na busca, no Chat e no Graph View
- **ID de Memória**: `MEM-AAAA[-MM[-DD[T<HH>[MM]]]]-SUFIXO6`, ex. `MEM-2026-09-23T12-7QF3K9`. Congelado na criação: corrigir a data não muda o ID
- **API para agentes** (Bearer `PKD_IMPORT_TOKEN`, ou sessão de login):
  - `POST /api/memories` — `{title, content (HTML), tags?, attachments?, date:{year, month?, day?, hour?, minute?, period?, duration?}, idempotency_key?}` → 201. `period` aceita `madrugada`, `manha`, `almoco`, `tarde`, `lanche`, `jantar` ou `noite`. A mesma `idempotency_key` devolve a Memória existente (200), sem duplicar
  - `GET /api/memories/{MEM-id}` e `PATCH /api/memories/{MEM-id}` (`title`, `content`, `tags`, `date` — `date` substitui a data inteira)
  - Sem `DELETE` e sem busca: apagar é ação do usuário na interface
- **Prompt para a Skill do Hermes**: [`docs/promptHermes.md`](promptHermes.md)

### Nota

Notas guardam um texto curto e de formatação simples (um endereço, um contato, uma lista). Cada Nota é um documento com busca, embeddings, Chat, Graph View, tags, anexos e links, mas vive **somente** no Mural de Notas — nunca na árvore normal, sem pai nem filhos. Termos em [`docs/adr/glossary.md`](adr/glossary.md).

- **Mural de Notas** (`#/notas`): o cabeçalho "NOTAS" da barra lateral abre uma grade de cards com título, trecho do texto, miniatura da primeira imagem e tags; favoritas primeiro, depois mais recentes. Respeita os filtros de tag e favoritos da barra lateral
- **Criar pela interface**: "+ Nova Nota" pede só o título e abre o editor completo (mesmo TipTap do Documento)
- **Sem hierarquia**: Nota não tem pai nem filhos (bloqueado no backend e na interface). Ícone padrão `bx-sticky-note`
- **Conversão só de ida**: arraste uma Nota para a árvore normal para virar Documento na posição solta (sem diálogo); arraste para o bloco MC para virar Memória (diálogo pede a Data da Memória, ano obrigatório). Corpo, tags, anexos e favorito são preservados; não existe conversão de volta
- **API para agentes** (Bearer `PKD_IMPORT_TOKEN`, ou sessão de login):
  - `POST /api/notes` — `{title, content (HTML)?, tags?, attachments?, favorite?, idempotency_key?, created_at?, updated_at?}` → 201. A mesma `idempotency_key` devolve a Nota existente (200), sem duplicar. `created_at`/`updated_at` só são honrados com Bearer
  - `GET /api/notes/{id}` e `PATCH /api/notes/{id}` (`title`, `content`, `tags`)
  - `GET /api/notes` (só sessão) — lista do Mural de Notas, com os mesmos filtros de tag/favorito da árvore
  - `POST /api/notes/{id}/convert` (só sessão) — `{to:"document", parent_id?, before_id?}` ou `{to:"memory", date:{year, ...}}`
- **Migração do app Notas (2026-09-26)**: as 74 notas ativas (não arquivadas, fora da lixeira) viraram Notas por `POST /api/notes`, com anexos, tags, favoritas (as notas fixadas) e as datas originais. Título = primeira linha da nota; linhas só de hashtags viraram tags. O script foi descartável e não está no repositório; detalhes em [`docs/proximosPassos.md`](proximosPassos.md)

## Como usar

### Busca híbrida (léxica + semântica)

O campo de busca da árvore lateral (topbar) sempre executa busca **híbrida**: o termo digitado é buscado tanto pelo motor léxico (FTS5 + `LIKE`, cobrindo título, corpo, tags e títulos de links externos) quanto pelo motor semântico (similaridade de cosseno sobre embeddings Gemini), e os dois rankings são fundidos por **Reciprocal Rank Fusion** (RRF, k=60) numa única lista plana ordenada por relevância.

- **Sem `GEMINI_API_KEY`**, ou antes do primeiro embed de um documento, a perna semântica fica vazia e o RRF degrada automaticamente para a ordem léxica — a busca nunca falha e nunca retorna erro.
- O score de similaridade **não é exibido** na interface: a fusão RRF consome apenas a *ordem* dos hits. Para observar a grandeza dos pisos de similaridade, use a densidade de arestas do Graph View.
- A busca abrange automaticamente ativos **e** arquivados enquanto o campo estiver preenchido; a view anterior (Ativos/Arquivados/Todos) é restaurada ao limpar a busca.
- Não há mais seletor "Léxica | Semântica" — a fusão é sempre automática.

### Chat com os documentos

O ícone 💬 na topbar abre a rota `#/chat`, uma conversa fundamentada **apenas**
no conteúdo do PKD. O caminho de uma pergunta:

1. **Recuperação** — a pergunta (concatenada com as últimas mensagens do
   usuário, para que "e sobre a fase escura?" ainda encontre o assunto do turno
   anterior) entra na **mesma busca híbrida** descrita acima.
2. **Piso de relevância** — se o melhor candidato semântico não atingir
   `chatRelevanceFloor` (~0,50), o servidor responde "não encontrei nada
   relevante" **sem chamar o modelo**. Isso existe porque a busca híbrida nunca
   retorna vazio: sem o piso, uma pergunta fora do acervo produziria uma
   resposta de conhecimento geral sob uma lista de fontes que não a sustenta.
3. **Contexto** — até 8 documentos, com o **corpo completo** (não trechos), sob
   um teto de tokens. Documento que não cabe é omitido, nunca truncado.
   Documentos protegidos por senha e na lixeira ficam fora. Cada documento leva
   uma linha `Data:` com a Data da Memória ou a data associada (com hora ou
   Período da Memória, quando existem), para o Chat responder "quando?" e
   "a que horas?".
4. **Resposta** — streaming SSE via `POST /api/chat`, com prompt de sistema
   estrito ("responda apenas com base nos documentos"). Fechar a aba cancela a
   geração.
5. **Atribuição** — a lista de **documentos consultados** vem do servidor, não
   do modelo, e por isso não pode ser alucinada. Cada item é um link que abre o
   documento em nova aba.

A conversa é **efêmera**: trocar de rota ou recarregar a página a descarta. O
botão **"Salvar como documento"** transforma a conversa num documento PKD
normal — indexado, versionado e linkável como qualquer outro.

O **Modelo de Chat** é escolhido em **Administração → Preferências → Chat com
os documentos** (chave `chat.model`). A lista vem da API do
Gemini e traz a versão mais recente de cada modelo Gemini 4 disponível para a
`GEMINI_API_KEY` do servidor. Não confundir com o modelo de
*embedding*, que é fixo: trocar o de Chat afeta apenas a próxima resposta,
enquanto trocar o de embedding exigiria reprocessar todo o acervo.

Decisões completas em [ADR-006](adr/006-chat-rag-sobre-documentos.md).

### Documentos relacionados

Use o campo **"Buscar documento para relacionar…"** na coluna _Documentos relacionados_ no rodapé do documento para criar relações entre documentos. As relações são **simétricas** — ambos os documentos exibem a mesma lista de relacionados. Para remover um vínculo, clique no ✕ ao lado do documento em qualquer um dos lados.

### Tags e cores

Digite no campo `+ tag` no cabeçalho do documento. Ao digitar, um dropdown sugere as tags já existentes no sistema — selecione ou continue digitando para criar uma nova. Confirme com `Enter` ou `,`.

Para personalizar a cor de uma tag, acesse **Administração → Tags**, clique no seletor de cor ao lado da tag desejada e confirme. A cor propaga imediatamente para os chips de tag na sidebar e no editor.

### Ícones dos documentos

Cada documento na árvore lateral possui um ícone [Boxicons](https://boxicons.com/) selecionável. Clique no ícone ao lado do título para abrir o seletor — há busca dinâmica por nome. Documentos com filhos ganham automaticamente um ícone de pasta; ao perder todos os filhos, voltam ao ícone padrão.

### Modo foco

Clique no botão de modo foco (⛶) na barra de ferramentas. O editor abre em uma janela separada sem sidebar, tags ou cabeçalho — apenas o conteúdo. Ao fechar a janela, o conteúdo editado é sincronizado de volta ao documento principal.

### Sub-documentos

Crie documentos filhos normalmente pela sidebar (clique direito → "Novo sub-documento"). Ao abrir o documento pai, os filhos diretos aparecem automaticamente como cards logo abaixo do conteúdo, com preview do texto. Clicar em um card navega para o sub-documento.

### Anexos e visualização

Arraste um arquivo ou clique em **"+ Anexar arquivo"**. Imagens exibem thumbnail diretamente; clicar em qualquer anexo abre um modal:

- **Imagem** → lightbox com zoom nativo do browser
- **PDF** → visualizador embutido
- **Áudio** → player HTML5
- **Vídeo** → player HTML5
- **Outros** → tela de download

### Redimensionar imagens

Insira uma imagem no editor (upload, URL ou colar). Passe o mouse sobre ela — uma alça azul aparece no canto inferior direito. Clique e arraste horizontalmente para ajustar a largura. Ao soltar, a nova largura é salva no documento automaticamente.

### Histórico de versões

Clique no botão `⏱` na barra de ações do documento. O dialog de histórico exibe todas as versões salvas com data/hora e preview do conteúdo.

- **Restaurar** — clique em "Restaurar esta versão" para reverter o documento ao snapshot selecionado. A restauração reutiliza o fluxo normal de save (incluindo bloqueio otimista e sincronia de links).
- **Excluir versão** — passe o mouse sobre uma versão para revelar o ícone de lixeira; confirme para excluí-la individualmente.
- **Configurar retenção** — em **Administração → Configurações**, ajuste o campo "Máx. versões por documento" (padrão 50, aceita 1–10000).

Saves idênticos não geram versão nova (dedup por SHA-256 do conteúdo).

### Arquivamento

Clique no ícone de caixa (📦) na barra superior do editor para arquivar ou desarquivar um documento. Ao arquivar:

- O documento e **todos os seus filhos** são arquivados recursivamente e trancados automaticamente
- Documentos arquivados somem da árvore principal e aparecem na view **Arquivados**
- Um documento arquivado pode ser editado se destrancado individualmente

Ao desarquivar o documento pai, **todos os filhos** são desarquivados em cascata e ficam novamente disponíveis na árvore principal.

### 2FA por e-mail e proteção de documentos

Ambos os recursos usam o mesmo canal de e-mail (Amazon SES) e ficam desativados até as quatro variáveis `SES_USERNAME`, `SES_PASSWORD`, `EMAIL_SENDER` e `EMAIL_2FA` estarem definidas (ver [Variáveis de ambiente](../README.md#variáveis-de-ambiente)). Sem elas, o login continua de etapa única, como antes.

**Login com 2FA (vinculado ao dispositivo)**

1. Digite a senha mestra normalmente.
2. Se o navegador não for reconhecido, um código de 6 dígitos chega por e-mail em `EMAIL_2FA` — digite-o na tela seguinte.
3. Uma vez validado, esse navegador é lembrado permanentemente (cookie de dispositivo) e não pede código de novo, mesmo após logout/login.
4. Para revogar todos os dispositivos (ex: perda de acesso a um navegador confiável), acesse **Administração → Configurações → Esquecer dispositivos confiáveis**. O próximo login em qualquer navegador volta a pedir código.

**Proteção de documento (criptografia em repouso)**

1. Abra o documento e clique no ícone de escudo (🛡) na barra de título.
2. O corpo é criptografado (AES-256-GCM, chave derivada de `PKD_PASSWORD`) e permanece visível apenas na sessão atual — você não perde o que estava editando. O ícone muda para escudo preenchido confirmando a proteção.
3. Ao reabrir o documento numa sessão nova (outro navegador, ou após logout/login), o editor mostra um painel de desbloqueio no lugar do conteúdo: clique em "Enviar código por e-mail", digite o código de 6 dígitos recebido e o conteúdo é decifrado para aquela sessão.
4. Documentos protegidos **saem da busca por conteúdo e dos embeddings semânticos** enquanto criptografados — o título continua pesquisável e visível na árvore, já que não é secreto.
5. Clique no escudo novamente para desproteger (exige que o documento já esteja desbloqueado na sessão atual).

> ⚠️ A chave de criptografia é derivada de `PKD_PASSWORD` — trocar a senha mestra torna documentos protegidos indecifráveis. Desproteja-os antes de rotacionar a senha.

### Armazenamento S3

Configure as variáveis `PKD_S3_BUCKET` e `PKD_S3_REGION` para habilitar o backend S3. Depois acesse **Administração → Storage**:

1. **Testar conexão** — verifica credenciais e acesso ao bucket
2. **Migrar para backend ativo** — copia todos os anexos do backend de origem para o ativo com verificação SHA256 por arquivo; exibe barra de progresso em tempo real e relatório final; idempotente (pode ser repetido após falha)
3. **Ativar S3** — troca o backend ativo; novos uploads vão para o S3
4. **Reconciliar S3 ↔ DB** — corrige `storage_location` no banco quando ele diverge do que existe no bucket (ex: após restore do DB); não move arquivos
5. **Reconciliar LOCAL ↔ DB** — mesmo que acima, para o backend local; sempre visível mesmo sem S3
6. **Limpar origem** — remove arquivos do backend anterior; **verifica** que existe cópia confirmada no backend ativo antes de cada exclusão; arquivos sem cópia são ignorados e reportados

Todas as operações (Migrar, Reconciliar, Limpar) são **assíncronas** com job tracking: barra de progresso durante execução e relatório detalhado ao concluir. Somente uma operação por backend por vez (segunda tentativa retorna 409).

Fluxo completo Local → S3:
```
Testar conexão → Migrar → Ativar S3 → Limpar origem (verificar ignorados = 0)
```

### Backup e restauração de anexos (S3)

Quando o backend ativo é S3, o PKD oferece backup/restauração assíncrona **sem materializar o ZIP no disco da instância de aplicação**:

1. **Backup assíncrono** — `Administração → Storage → Backup assíncrono (S3)`. Pipeline `archive/zip → io.Pipe → manager.Uploader` grava o ZIP diretamente no bucket em `<prefix>/_backup-tmp/<job-id>.zip`. Retorna URL pré-assinada (TTL 15 min) para download direto S3 → navegador. Progresso e contadores via polling.
2. **Restauração assíncrona** — `Administração → Storage → Restauração assíncrona` aceita ZIP gerado pela aplicação. Restauração **cross-backend** (ZIP de prod S3 restaurado em dev local e vice-versa) e **in-place** (mesmo backend, recupera arquivos perdidos). 3 modos de conflito: `sobrescrever` (padrão), `manter existente`, `abortar`.
3. **Manifesto interno** (`manifest.json` como última entrada do ZIP) — mapeia SHA256 → `stored_filename`s. Dedup natural quando múltiplas linhas de `attachments` compartilham o mesmo conteúdo; fan-out automático no restore.
4. **Integridade** — cada entrada restaurada tem hash verificado antes de gravar. Hash mismatch é relatado por arquivo sem abortar a operação (FR-008). Entradas órfãs (SHA256 sem linha em `attachments`) são ignoradas e listadas no resultado.
5. **Limpeza automática** — no startup, sweep não-bloqueante remove objetos em `_backup-tmp/` com idade > 24h (recuperação de crashes).
6. **Concorrência** — uma operação ativa por backend por vez; segunda requisição retorna 409.

**IAM mínimo**: `s3:GetObject`, `s3:PutObject`, `s3:DeleteObject`, `s3:ListBucket`, `s3:DeleteObjects`, `s3:AbortMultipartUpload`.

Endpoints legados (`/api/admin/storage/backup-attachments` síncrono local) continuam funcionando.

Detalhes operacionais em [`docs/operations.md`](operations.md).

### Importar imagens externas

Ao colar conteúdo de outra página (blog, artigo, e-mail), imagens com URL externa ficam referenciadas no documento mas não são armazenadas no PKD — podem quebrar se o site original sair do ar.

**No editor** — quando o documento aberto contém imagens externas, um botão `🌐⬇` aparece na barra de ferramentas. O botão fica desabilitado durante a importação (evita duplo-clique) e desaparece imediatamente ao concluir quando não restam mais imagens externas. Um feedback inline exibe quantas foram importadas e quantas falharam (visível por 5 segundos).

**Em lote via Administração → Arquivos** — a seção "Imagens externas" lista todos os documentos com imagens externas, com o número de imagens por documento. Clique em "🌐⬇ Importar" ao lado de cada documento para importar individualmente. Se o documento importado estiver aberto no editor, o conteúdo é atualizado automaticamente sem necessidade de recarregar a página.

As imagens importadas passam a aparecer na grade de "Arquivos anexados" e ficam disponíveis mesmo se o site externo for removido.

### Importar e exportar Markdown

- **Exportar** — clique em **⬇ .md** na barra de ferramentas. O browser baixa imediatamente o arquivo `<título>.md` com o conteúdo do documento convertido para Markdown (headings `#`, código em triple-backtick, links `[Documento]` preservados).
- **Importar** — clique em **⬆ .md**, escolha um arquivo `.md`/`.markdown`/`.txt` no seletor do sistema. O conteúdo é convertido e inserido na posição atual do cursor (ou no fim do documento, se o editor não estiver focado). Desabilitado em documentos trancados. Suporta headings, listas (incluindo checklist quando **todos** os itens da lista usam `- [ ]`/`- [x]`), tabelas e formatação inline.

### Diagramas Mermaid

Um bloco de código com fence ` ```mermaid ` renderiza o diagrama automaticamente. O código-fonte fica **oculto por padrão** — apenas o diagrama é exibido, com um chip `</>` no canto superior direito do bloco.

- Clique no diagrama **ou** no chip para alternar a exibição do código-fonte.
- Posicionar o cursor dentro do código (para editá-lo) revela a fonte automaticamente; ela volta a ocultar-se ao mover o cursor para fora do bloco.
- Funciona em documentos trancados — o chip continua alternando a visualização mesmo sem poder editar.
- Blocos de código de outras linguagens (` ```js `, ` ```python `, etc.) não são afetados — permanecem sempre com o código visível, sem renderização.

### Links inline no editor

Digite `[` em qualquer posição do editor. Um dropdown de autocomplete aparece buscando documentos pelo título em tempo real (FTS5). Continue digitando para filtrar os resultados; use ↑/↓ para navegar, `Enter` ou clique para confirmar.

Ao selecionar, o texto digitado é substituído por um **chip de link** clicável com o título do documento. Clicar no chip navega para o documento vinculado. Os links são bidirecionais — ambos os documentos exibem a relação no painel "Documentos relacionados" e no Graph View (aresta de tipo _link_).

No export Markdown (botão `⬇ .md`), chips de link são convertidos para `[Título do Documento]`.

---

### Graph View

Acesse pelo ícone 🕸️ na barra superior. O grafo mostra:

- **Nós de documento** → círculos coloridos pela tag primária
- **Nós de tag** → círculos com borda tracejada rosa
- **Arestas de hierarquia** → linhas tracejadas `--accent` entre pai e filho
- **Arestas de link** → relações manuais entre documentos (azul)
- **Arestas de tag** → relação documento ↔ tag (rosa)
- **Arestas semânticas** → similaridade de conteúdo via Gemini embeddings (roxo tracejado); visíveis quando `GEMINI_API_KEY` está configurada

O campo de **filtro da barra superior** também atua no grafo — ao digitar, apenas os nós que correspondem ao filtro são exibidos, mantendo as arestas de seus vizinhos diretos para preservar o contexto.

**Toggles de visibilidade** (independentes, sem reiniciar simulação):

| Toggle | O que controla |
|---|---|
| **Hierarquia** | Exibe/oculta arestas e nós de relação pai/filho |
| **Links entre docs** | Exibe/oculta arestas e nós de relação manual entre documentos |
| **Relações com tags** | Exibe/oculta arestas e nós de tag |
| **Semântico** | Exibe arestas de similaridade semântica (requer `GEMINI_API_KEY`); ao ativar, detecta comunidades via Louvain, colorindo nós por cluster e posicionando-os em layout agrupado; legenda filtra comunidades individualmente ou em bloco |
| **Todos os docs** | Força exibição de todos os documentos, mesmo sem conexões |

Clicar em um nó de tag filtra o grafo por aquela tag. Clicar em um nó de documento navega para o documento.

**Embeddings semânticos** são gerados proativamente em background: no startup do servidor, ao criar/editar documentos e a cada `PKD_EMBED_SWEEP_MINUTES` minutos. Os vetores ficam armazenados no próprio SQLite — o grafo semântico carrega instantaneamente sem nova chamada à API no momento do clique no toggle.

**Comunidades semânticas** — ao ativar o toggle Semântico o PKD detecta comunidades automaticamente:

- Algoritmo **Louvain local-moving** (JS puro, sem dependências) sobre o grafo de similaridade visível
- Nós coloridos por comunidade via ângulo dourado HSL — suporta qualquer número de clusters sem paleta fixa
- Singletons (nós sem aresta semântica com peso suficiente) exibidos em cinza
- Layout inicial em posições circulares por cluster, forças `forceX`/`forceY` mantendo agrupamento
- **Legenda interativa**: checkbox por comunidade + checkbox "Todas"; visibilidade via D3 `display` sem reiniciar a simulação física
- Barra de status exibe `N nós · M arestas · K comunidades`

## Modelo de dados

| Tabela | Descrição |
|---|---|
| `documents` | Documentos com hierarquia via `parent_id`, soft-delete, versionamento otimista |
| `documents` (Memória) | Memória = documento com `memory_id` não nulo. Colunas `memory_id` (ID público, `UNIQUE`), `memory_hour`, `memory_minute`, `memory_period`, `memory_key` (idempotência, `UNIQUE`); dia em `assoc_year/month/day` |
| `documents` (Nota) | Nota = documento com `is_note = 1`. Coluna `note_key` (idempotência, `UNIQUE`); sem pai nem filhos, fora da árvore normal |
| `document_links` | Arestas simétricas entre documentos; o "outro doc" é derivado via `CASE WHEN` independente de qual lado é `source_id`. Flag `manual` distingue links do painel de notas relacionadas |
| `document_urls` | URLs externas com título opcional associadas a documentos |
| `attachments` | Metadados de arquivos; binários em volume externo com path sharding |
| `tags` + `document_tags` | Tags normalizadas com campo `color`; join N:N com documentos |
| `documents_fts` | Tabela virtual FTS5 (contentless) para busca full-text |
| `share_links` | Links públicos com hash de token e campo `revoked_at` |
| `document_embeddings` | Cache de vetores semânticos: `embedding` BLOB float32 LE (3072 dims em ambos os modelos suportados), `content_hash` SHA-256 sobre nome do modelo + texto formatado, para invalidação. Gerenciado pelo worker proativo; limpeza automática de docs trashed/archived a cada sweep |
| `settings` | Configurações persistidas em chave-valor (`chat.model`, retenção de versões, backend de armazenamento). O modelo de *embedding* **não** vive aqui: é constante compilada |
| `document_versions` | Snapshots de conteúdo com dedup SHA-256 e retenção configurável |

## Bundle do editor para o app móvel (pkdMobile)

`npm run build:editor` (dentro de `frontend/`) gera uma build separada de `editor.html` em `frontend/dist-editor/` (`base: './'`, sem o service worker/manifest da PWA), com as mesmas extensões TipTap da PWA (`src/lib/editor/extensions.js`). O `pkdMobile` vendoriza esse bundle via `scripts/update-editor-bundle`; ver [ADR pkdMobile 0002](https://github.com/edalcin/pkdMobile/blob/main/docs/adr/0002-editor-rico-webview-tiptap.md).
