# Changelog

Todas as mudanças notáveis nesta aplicação.

Formato baseado em [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/).

## [Unreleased]

### Adicionado

- **Calendário de Memórias** (`#/memorias/calendario`, botão 🗓️ na barra) — o mesmo calendário mensal do 📅, só com Memórias, cada uma no dia da **Data da Memória** (não no `created_at`). O detalhe do dia mostra a hora ou o Período antes do título, na ordem da árvore MC. Memórias com mês e sem dia ficam na faixa "Neste mês, sem dia"; Memórias só com ano não aparecem. Segue o filtro Ativos/Arquivados/Todos da sidebar: `GET /api/memories` aceita `?view=archived|all` (padrão: ativas, como antes).
- **`GET /api/notes` devolve `body_html`, `tags` e `updated_at`** — o app Android (pkdMobile) põe todas as Notas no cache com um só pedido. `body_html` vem vazio em Nota cifrada. Mudança aditiva: a PWA ignora os campos novos.
- **`GET /api/memories` devolve `body_html`** — pelo mesmo motivo (cache das Memórias no pkdMobile). Vazio em Memória cifrada.
- **Mural de Notas** (`#/notas`, Spec #8) — a lista de Notas sai da sidebar; o cabeçalho "NOTAS" abre na coluna central uma grade de cards em ordem por linha (título, até 4 linhas de texto e o thumbnail da primeira imagem, todos com a mesma altura; tags, data relativa; 1→4 colunas em 640/960/1280px) com rolagem infinita no cliente (blocos de 40; `GET /api/notes` não muda). Um clique abre a Nota na visão normal de Documento (`#/doc/{id}`), com as associações na coluna da direita e um botão "← Mural de Notas" no lugar do breadcrumb. O Editor ganha "Converter em Memória" e "Converter em Documento" (só em Notas; o Documento vai para a raiz); deletar e arquivar uma Nota voltam ao Mural. Os drags de conversão (Nota → bloco MC, Nota → árvore) saem com a lista.
- **Link no corpo** (`docs/adr/glossary.md`) — o servidor muda toda URL `http(s)://` do corpo para um link clicável na gravação (`security.LinkifyHTML`, chamado por `SanitizeEditorHTML`). Vale para Documento, Nota e Memória, e para todas as origens (editor, captura, pkdMobile, API, import). Uma migração na partida (`store.linkifyBodies`) corrige os corpos antigos e muda só o `body_html`: o `version`, o `updated_at` e o histórico de versões não mudam, e os corpos cifrados ficam de fora. **Faça backup do `DB_PATH` antes do deploy.**
- **`POST /api/documents` aceita o Bearer `PKD_IMPORT_TOKEN`** (agentes, ex.: Hermes) — mesmo padrão de `/api/notes` e `/api/memories` (`tokenOrSession`). O corpo ganha `content` (HTML sanitizado), `tags`, `attachments` (base64) e `idempotency_key` (coluna nova `documents.doc_key`, índice único parcial; a mesma chave devolve o Documento existente com 200). O Documento entra no FTS e no embedder na criação. Sem `parent_id`, fica na raiz. Só a criação aceita Bearer.
- **`GET /api/attachments/{id}` aceita o Bearer `PKD_IMPORT_TOKEN`** — o Hermes baixa anexos de Notas e Memórias (ex.: uma Nota que só tem uma imagem). Anexo de Documento devolve 404 para o token, e anexo de item cifrado devolve 403. `DELETE` continua só com sessão.
- **Skill única do Hermes** — `docs/promptHermes.md` (substitui `docs/promptMcHermes.md`) cobre Nota, Memória e Documento, com regras para escolher o tipo.

### Mudado

- **Modelos do Chat vêm da API do Gemini**: Administração → Preferências lista a versão mais recente de cada modelo Gemini 4 disponível para a `GEMINI_API_KEY` do servidor (`GET /api/admin/chat-models`), no lugar da lista fixa no código. O padrão passa a ser o Gemini 4 Helium. Ver ADR-006 D9.
- **Autolink do editor** — só `http://` e `https://` viram link quando você digita (`shouldAutoLink`), a mesma regra do servidor. `www.x` e `x.com` não viram mais link.

### Removido

- **`POST /api/import`** e `ImportTokenAuth` — rota legada do app Notas (desligado). Forçava a tag `notas` e não indexava o Documento na criação (só entrava na busca depois de um restart). Use `POST /api/documents` com Bearer.

### Corrigido

- **`POST /api/documents` com `parent_id` inexistente** devolvia 500; agora 400 `parent not found`.
- **Replay de `idempotency_key` depois da lixeira devolvia 500** (`POST /api/notes`, `/api/capture`, `/api/memories`, `/api/documents`). A busca da chave ignorava itens na lixeira, e o `INSERT` batia no índice único (`note_key`/`memory_key`/`doc_key`). Caso real: o pkdMobile mandou uma captura, o PKD criou a Nota mas a resposta não chegou, e a Nota foi para a lixeira na PWA. Cada novo envio da fila recebia 500, e a fila do app ficou parada. Agora o replay de uma chave de item na lixeira devolve **410 Gone** e não cria nada (`store.ErrKeyTrashed`).
- **Autosave em loop no editor** — o `$effect` que chama `editorInstance.setEditable(...)` roda de novo a cada `doc =` (também depois de cada gravação), e o TipTap emite `update` por padrão em `setEditable`. O `update` agendava outro autosave, então um documento aberto e editado uma vez gravava a cada 5 s para sempre (em produção: Memória 456 com 176 versões, Nota 553 com 40 versões em 4 min). Depois de converter a Nota aberta em Memória, o loop gravava o estado antigo da Nota e o ícone da Memória voltava para `bx-sticky-note`. Agora `setEditable(..., false)`. Sem teste automático: o frontend não tem test runner; verificado no navegador (1 edição → 1 `PUT`; conversão com a Nota aberta → 0 `PUT`).
- **Chat não sabia as datas** — à pergunta "Quando foram estes eventos?" o chat dizia que os documentos não informavam a data, mas os documentos tinham a Data da Memória / data associada preenchida. `retrieveChatContext` mandava ao modelo só título e corpo; as colunas `assoc_year/month/day` eram lidas e descartadas. Agora cada documento do prompt leva uma linha `Data:` na precisão conhecida (`AAAA`, `MM/AAAA`, `DD/MM/AAAA`, mais a hora `14h`/`14h05` ou o Período `, almoço (12–15h)` da Memória), e o `chatSystemPrompt` explica que essa linha é a data do evento. `scanDocRows` passa a ler `memory_hour/minute/period`, então as listas da API também devolvem esses campos (aditivo).

## [1.3.0] - 2026-09-26

### Corrigido

- **`/healthz` travava o servidor inteiro** — `QueryRow("SELECT 1").Err()` não devolve a conexão ao pool (só `Scan` devolve) e o pool do SQLite tem uma conexão só (`SetMaxOpenConns(1)`). Depois da primeira checagem de saúde, toda consulta seguinte esperava para sempre. Agora usa `Scan`. Teste: `internal/server/handlers_health_test.go`.
- **Bloco Notas perdia o filtro de tag/favoritos** — `loadNotes()` usava "sem filtro" como padrão, então qualquer recarga depois de renomear, arquivar, mandar para a lixeira, criar ou converter mostrava todas as Notas com a tag ainda marcada. Agora usa o filtro ativo (como `loadTree`), a barra lateral recarrega as Notas sempre que o filtro muda e respostas atrasadas são descartadas.

### Operação

- Notas ativas do app Notas migradas para Notas (homologação e produção, 2026-09-26); app Notas desligado no EC2.

### Adicionado

- **Nota — terceiro tipo de conteúdo** — mirror de Memória Cronológica, ver `docs/proximosPassos.md` (Q1–Q20) e `docs/adr/glossary.md`:
  - `internal/store/notes.go` (novo): `CreateNote` (idempotência, `created_at`/`updated_at` explícitos), `GetNote`, `ListNotes` (favoritas primeiro, depois `created_at` desc; filtro de tag/favorito), `NoteDocIDs`, guards de hierarquia (`ErrNoteHierarchy`), `ConvertNoteToDocument`/`ConvertNoteToMemory` (conversão só de ida, Q3).
  - `internal/store/migrate.go` — colunas `is_note`, `note_key` + índice `UNIQUE` parcial em `documents`.
  - `internal/store/documents.go` — `Create`/`Move`/`Reorder` rejeitam hierarquia com Nota; `ListTree`, `RootStats` e `listByTags` excluem Notas; `GetByID` devolve `is_note`.
  - `internal/server/handlers_notes.go` (novo): `POST /api/notes`, `GET`/`PATCH /api/notes/{id}`, `GET /api/notes` (só sessão), `POST /api/notes/{id}/convert` (só sessão). Reutiliza o middleware `tokenOrSession`.
  - Frontend: `stores/notes.js`, `NewNoteDialog.svelte`, diálogo de conversão para Memória — **novos**. Bloco "Notas" na barra lateral (`Sidebar.svelte`), colapsado por padrão, com "+ Nova Nota" e drag-and-drop para converter (soltar na árvore normal → Documento; soltar na MC → diálogo de Data da Memória). `TreeNode.svelte` bloqueia drag/drop de Notas em resultado de busca. `documents.js`/`Admin.svelte` recarregam a lista de Notas em arquivar/lixeira/restaurar/renomear.

- **Anexos de documentos protegidos: cifra em repouso + exigência de desbloqueio** — a proteção de documento passa a cobrir os arquivos associados, não só o corpo:
  - `POST /api/documents/{id}/protect` cifra cada anexo do documento com AES-256-GCM (`security.EncryptBlob`, mesma chave derivada de `PKD_PASSWORD`) antes de cifrar o corpo; falha em qualquer etapa desfaz o parcial (best-effort) e retorna 500, de modo que corpo e arquivos nunca ficam em estados diferentes. `/unprotect` e a desproteção em lote da Administração revertem os arquivos junto com o corpo. Nova coluna `attachments.encrypted`.
  - Novo portão de acesso: `GET/POST/DELETE` de anexos de um documento protegido exigem que a sessão já tenha passado pelo desbloqueio por e-mail (`403 {"error":"unlock required"}`). Antes, `GET /api/attachments/{id}` servia o arquivo de qualquer documento sem checar proteção — o corpo ficava trancado, os anexos não.
  - Upload em documento protegido nasce cifrado (nenhum passo manual). O download decifra em memória e continua suportando Range/206.
  - `size_bytes` e `content_sha256` continuam descrevendo o **plaintext**: o ZIP de backup guarda anexos decifrados (o manifesto indexa por hash do conteúdo) e o restore recifra o que pertence a documento protegido. A migração local↔S3 copia o ciphertext verbatim e pula a checagem de hash nessas linhas.
  - Compartilhamento público de documento protegido agora é recusado (`409`); links legados que apontem para documento protegido respondem `404`, inclusive nos anexos.
  - Endpoints legados `/api/admin/storage/{backup,restore}-attachments` copiam bytes por chave, sem vínculo com a tabela `attachments` — anexo cifrado entra e sai como ciphertext nesse par (simétrico, então o round-trip com ele mesmo funciona). Use o pipeline assíncrono para backup com anexos protegidos.

- **Editor: colapso de código Mermaid + Importar Markdown** — `frontend/src/lib/editor/mermaid-code-block.js` e `frontend/src/lib/components/Editor.svelte`:
  - Blocos de código com fence ` ```mermaid ` (ou conteúdo detectado por padrão de sintaxe) escondem o código-fonte por padrão, mostrando apenas o diagrama renderizado; um chip `</>` no canto do bloco alterna a exibição. Clicar no diagrama tem o mesmo efeito.
  - O código-fonte também reaparece automaticamente quando o cursor do editor está posicionado dentro do bloco, via `Decoration` de um novo `Plugin` do ProseMirror (`addProseMirrorPlugins`), e volta a ocultar-se ao sair.
  - Blocos de código de outras linguagens não são afetados.
  - Novo botão **⬆ .md** na toolbar, ao lado do já existente **⬇ .md**: abre um seletor de arquivo e insere o `.md`/`.markdown`/`.txt` escolhido na posição do cursor (fim do documento se o editor não estiver focado). Reaproveita o pipeline de conversão já usado pelo paste de Markdown (`marked` + `DOMPurify` + `PMParser.replaceSelection`), extraído para a função compartilhada `insertMarkdownIntoView`. Desabilitado em documentos trancados.

- **Busca híbrida por fusão RRF** — `GET /api/tree?q=…` deixa de alternar entre modo léxico e semântico e passa a rodar sempre os dois recuperadores, fundindo o resultado por **Reciprocal Rank Fusion** (`k=60`, `internal/store/search.go:FuseRRF`):
  - `SearchStore.LexicalDocIDs` — FTS5 (até 100 candidatos) sempre seguido de `LIKE` (cobre `document_urls.title`, que o FTS5 não indexa), deduplicado e concatenado.
  - `LinkStore.SemanticSearchDocIDs` — cosseno sobre embeddings Gemini; piso reduzido de `0.45` para `0.30` e top-k elevado de `50` para `100` (o RRF já pondera por posição de rank, não por corte rígido de similaridade). Retorna lista vazia (não erro) quando `GEMINI_API_KEY` está ausente — antes retornava `503` via `handleTree`.
  - `DocumentStore.ListByIDsFiltered` substitui `ListByIDs`: reaplica os filtros de view/tags/favorito da árvore sobre os IDs já fundidos pelo RRF.
  - Resultado: lista plana ordenada pelo rank fundido; `Score` no JSON continua sendo a similaridade de cosseno (não o score RRF) quando o documento também veio da perna semântica.
  - Frontend: removido o `<select>` "Léxica | Semântica" da topbar e os stores `searchMode`/`semanticAvailable`; `loadTree` perde o fallback de 503.
  - Ver `docs/adr/002-hybrid-search-rrf-fusion.md`.

- **Administração: desproteger documentos em lote** — nova aba "🛡️ Protegidos" lista todos os documentos criptografados em repouso (`GET /api/admin/protected`). O usuário seleciona um, vários, ou todos via checkbox e dispara uma única solicitação de código 2FA por e-mail (`POST /api/admin/unprotect/request`) que autoriza desproteger o lote inteiro de uma vez (`POST /api/admin/unprotect`) — mesmo padrão de geração de códigos de backup (solicita código → e-mail → confirma → executa). Antes, desproteção só era possível documento-a-documento, cada uma exigindo desbloquear o documento na sessão com um código próprio. Falha de decifração por documento (ex.: `PKD_PASSWORD` trocada após a proteção) não aborta o lote — o id entra em `failed` na resposta.

- **2FA por e-mail (login vinculado ao dispositivo) + criptografia de documentos** — dois recursos opt-in habilitados quando as quatro variáveis `SES_USERNAME`, `SES_PASSWORD`, `EMAIL_SENDER` e `EMAIL_2FA` estão definidas:
  - **Login com 2FA por e-mail:** após a senha mestra, se o navegador não for um dispositivo confiável, um código de 6 dígitos é enviado por e-mail (Amazon SES SMTP, `internal/email`); ao acertar o código o dispositivo é lembrado permanentemente (cookie `pkd_device`, tabela `trusted_devices`) e não é mais solicitado nesse navegador. Endpoint `POST /api/login/2fa`.
  - **Proteção de documento (criptografia em repouso):** ícone de escudo na barra de título alterna Proteger/Desproteger. Um documento protegido guarda o corpo como AES-256-GCM (`internal/security/crypto.go`; chave derivada de `PKD_PASSWORD`) na coluna `documents.encrypted`; título/ícone/tags continuam visíveis na árvore, mas o conteúdo some da busca full-text e dos embeddings semânticos enquanto protegido. Abrir o documento envia um novo código por e-mail; após validado, o corpo é decifrado e permanece aberto pelo resto da sessão do servidor (reinício do servidor tranca novamente). Endpoints `POST /api/documents/{id}/protect`, `/unprotect`, `/unlock/request`, `/unlock`.
  - **Administração:** botão "Esquecer dispositivos confiáveis" (`POST /api/admin/trusted-devices/forget`) revoga todos os dispositivos, exigindo código no próximo login em qualquer navegador; status do 2FA exposto em `GET /api/admin/settings` (`email_2fa_enabled`).
  - Novas variáveis de ambiente: `SES_USERNAME`, `SES_PASSWORD`, `EMAIL_SENDER`, `EMAIL_2FA`, `SES_HOST` (padrão `email-smtp.us-east-1.amazonaws.com`), `SES_PORT` (padrão `587`). Recurso totalmente opt-in — sem as quatro variáveis obrigatórias, o login permanece de etapa única, como antes.
  - ⚠️ Trocar `PKD_PASSWORD` torna documentos já protegidos indecifráveis (a chave é derivada da senha mestra) — é preciso desprotegê-los antes de rotacionar a senha.

- **Dashboard na Administração** — nova aba "📊 Início" como tela padrão da área administrativa:
  - Cards de resumo: total de documentos, arquivos associados, links e tags (via `GET /api/admin/stats`)
  - Cards de uso de disco: banco de dados, WAL (SQLite), arquivos associados e total — movidos da aba Storage para o Dashboard
  - Botão 🔄 atualiza stats e disco simultaneamente

- **Grafo semântico: clusters por comunidade Louvain** — ao ativar o toggle Semântico:
  - Correção de bug: `GET /api/graph?all=true` é chamado automaticamente no modo semântico, garantindo que todos os nós referenciados pelas arestas semânticas estejam presentes (antes o grafo retornava "0 nós · 0 arestas")
  - Algoritmo **Louvain local-moving** (nível único, JS puro, `frontend/src/lib/graph/community.js`) detecta comunidades no subgrafo de arestas semânticas visíveis; sem nova dependência npm
  - Nós coloridos por comunidade via ângulo dourado HSL; singletons em cinza (`#94a3b8`)
  - Layout inicial posiciona cada cluster em posição circular com forças `forceX`/`forceY` (strength 0.18); força `center` desativada no modo semântico
  - `toggleSemantic` chama `loadGraph()` ao ligar e ao desligar — garante refetch do conjunto correto de nós
  - Barra de status exibe `N nós · M arestas · K comunidades`
  - **Legenda de comunidades** (visível apenas no modo Semântico): checkbox por comunidade + "Todas" para marcar/desmarcar em bloco; visibilidade aplicada via D3 `display` sem reiniciar simulação física

- **Progresso em tempo real para Migrar / Reconciliar / Limpar origem** — as três operações de storage eram síncronas e bloqueavam o request sem feedback. Agora são assíncronas com job tracking (mesmo padrão do backup S3):
  - Endpoints renomeados: `/migrate-start`, `/reconcile-start`, `/cleanup-source-start` retornam `202 Accepted + job_id`; polling via `GET /api/admin/storage/jobs/{id}` existente.
  - Barra de progresso `<progress>` com `X / Y arquivos (N%)` durante execução.
  - Relatório final ao concluir: `total_found / copiados|corrigidos|removidos / erros`.
  - `BackupJobManager` passa a rastrear jobs de `kind = "migrate" | "reconcile" | "cleanup"` além de `"backup"`. Novo struct `StorageOpSummary` (total_found, succeeded, skipped, errors) como campo `Job.StorageOp`.
  - Callbacks `onProgress(processed, total int64)` adicionados a `MigrateToBackend`, `ReconcileStorageLocations` e `CleanupSource` em `store/attachments.go`.
  - Gate de concorrência: migrate/cleanup usam `currentBackendKind()` como chave; reconcile usa `reconcile-<backend>`.

- **Reconciliar LOCAL ↔ DB** — novo botão sempre visível (mesmo sem S3 configurado). Usa a mesma função `ReconcileStorageLocations` passando o backend local como origem. Útil após restore do DB quando os arquivos estão no disco mas o banco registra `storage_location = 's3'`.

### Corrigido

- **Limpar origem verifica cópia antes de apagar** — `CleanupSource` agora chama `target.Get(key)` para confirmar que o arquivo existe no backend ativo antes de deletá-lo da origem. Arquivos sem cópia confirmada são contados em `skipped` e **não são apagados**, prevenindo perda de dados. O relatório final exibe `candidatos / removidos / ignorados (sem cópia no destino)` com aviso orientando re-execução da migração se `skipped > 0`.

### Documentação

- `docs/operations.md` — seção "Migração, reconciliação e limpeza" reescrita para refletir comportamento assíncrono, novo botão LOCAL↔DB e semântica segura do Limpar origem.
- `README.md` — tabela de funcionalidades e seção "Armazenamento S3" atualizadas.
- `docs/c4/component.md` — descrições de `BackupJobManager`, `storage_handlers` e `AttachmentStore` atualizadas.

- **Importar imagens externas como attachments** — conteúdo colado de outros sites frequentemente contém `<img src="https://...">` externos que podem quebrar se o site original sair do ar.
  - **Editor**: botão `🌐⬇` na barra de ferramentas, visível apenas quando o documento aberto tem imagens externas. Um clique baixa todas as imagens, cria attachments inline e reescreve os `src` numa única transação ProseMirror (= um passo de undo).
  - **Admin → Arquivos**: nova seção "Imagens externas" lista todos os documentos com imagens externas (contagem por documento); botão "Importar" por linha. Após importação a seção e a grade de anexados são atualizadas automaticamente.
  - Endpoint `POST /api/documents/{id}/attachments/from-url` — baixa uma URL única e cria attachment inline; reutiliza `CreateFile` e respeita `PKD_MAX_IMAGE_MB`.
  - Endpoint `GET /api/admin/external-images` — varre `body_html` de todos os documentos não-deletados.
  - Endpoint `POST /api/admin/documents/{id}/import-external-images` — importa em lote, reescreve body e salva. Falhas individuais são não-fatais (contabilizadas em `failed`).
  - Segurança: `imagefetch.go` implementa fetch SSRF-safe com `net.Dialer.Control` que rejeita conexões a endereços privados, loopback, não-especificados, link-local, multicast e os CIDRs adicionais `169.254.0.0/16` (metadata cloud) e `100.64.0.0/10` (CGNAT), verificados após resolução DNS.

### Corrigido

- **Botão de importação de imagens externas** — comportamento corrigido e aprimorado:
  - Botão desabilitado durante a operação para evitar importações duplicadas por double-click.
  - Desaparece imediatamente após a importação quando não restam mais imagens externas (driven por `$derived.by` com `editorTick` como dependência reativa explícita, garantindo recálculo síncrono pós-dispatch).
  - Permanece visível e habilitado (com ícone ✓) quando a importação termina mas ainda existem imagens externas não importadas (ex: falhas parciais), permitindo retry.
  - Feedback inline na toolbar: mostra "N importada(s) / N falhou" por 5 segundos após a operação.
- **Editor não atualizava após import via Admin** — ao importar imagens pela aba Arquivos da Administração, o documento aberto no editor continuava exibindo os `src` externos (stale). Adicionado `docBodyRefreshedSignal` no store de documentos: Admin dispara o sinal após import; Editor escuta e atualiza o conteúdo via `editorInstance.commands.setContent` sem re-montar o editor nem recarregar a página.

- **Backup assíncrono de anexos com backend S3** (`005-s3-attachments-backup` US1)
  - Novo endpoint `POST /api/admin/storage/backup-start` cria job assíncrono que gera ZIP diretamente no bucket S3 sem materializar no disco da instância de aplicação (`io.Pipe` + `manager.Uploader` para multipart streaming).
  - ZIP gravado em prefixo reservado `_backup-tmp/<job-id>.zip`.
  - URL pré-assinada `GetObject` com TTL de 15 minutos para download direto S3 → navegador.
  - Endpoint `GET /api/admin/storage/jobs/{id}` para polling de status (running/succeeded/failed + progresso `processed/total`).
  - Endpoint `POST /api/admin/storage/jobs/{id}/download-url` para regenerar URL pré-assinada quando expira.
  - Manifesto interno `manifest.json` (última entrada) mapeia SHA256 → `stored_filename`s + tamanho + MIME, permitindo restauração backend-agnóstica.
  - Dedup natural por SHA256: anexos com mesmo conteúdo geram uma única entrada no ZIP.
  - Backfill automático de `content_sha256` em linhas que ainda não têm o hash (típico de uploads históricos no backend local).
  - Sweep não-bloqueante no startup remove ZIPs temporários órfãos com idade > 24h.
  - Tracking de jobs em memória com `BackupJobManager` (mutex + LRU cap 50, single-in-flight por backend, `ErrJobInFlight` → HTTP 409).

- **Restauração assíncrona cross-backend e in-place** (`005-s3-attachments-backup` US2/US3)
  - Novo endpoint `POST /api/admin/storage/restore-start` aceita ZIP do backup (mesmo formato local e S3).
  - Backend S3: stream-upload do ZIP recebido para `_backup-tmp/<job-id>-restore.zip` → `S3RangeReaderAt` (Range GETs como `io.ReaderAt`) → `archive/zip` → fan-out `Put` por `stored_filename`.
  - Backend local: temp file em `attachmentsDir` → `os.File` como `io.ReaderAt` → mesmo fluxo.
  - Cross-backend: ZIP de produção (S3) restaurado em desenvolvimento (local) e vice-versa.
  - In-place: ZIP restaurado no mesmo backend recupera arquivos perdidos.
  - 3 modos de conflito quando chave de destino já existe: `overwrite` (padrão), `keep`, `abort`.
  - Verificação de integridade SHA256 inline para cada entrada (per-entry failure isolation, FR-008).
  - Entradas órfãs (SHA256 sem linha correspondente em `attachments`) são ignoradas e listadas no resultado do job.
  - Cleanup do ZIP temporário garantido via `defer` + `recover()` em sucesso, falha ou panic.

- **Índice `idx_attachments_content_sha256`** para suportar lookup eficiente durante restauração.

- **UI Admin → Storage**: dois blocos novos quando backend ativo é S3 ("Backup assíncrono (S3)") e para qualquer backend ("Restauração assíncrona") com polling 2s, contadores, countdown da URL pré-assinada e lista colapsável de entradas ignoradas.

### Documentação

- `docs/operations.md` — seção nova "Backup e restauração de anexos (S3)" com fluxo de uso, IAM mínimo, sweep automático e regras de concorrência.
- `UNRAID.md` — nota sobre restauração cross-backend a partir de produção.

### Notas operacionais

- Política IAM mínima inclui agora `s3:DeleteObjects` (sweep) e `s3:AbortMultipartUpload`. Operações em buckets existentes podem precisar atualização da policy.
- Endpoints legados `/api/admin/storage/backup-attachments` (GET) e `/api/admin/storage/restore-attachments` (POST) continuam funcionando para o backend local. Marcados como legacy em comentário no código; remoção planejada para release futura após validação dos novos endpoints em produção.

## Histórico resumido por data

Resumo que antes ficava no `README.md`, da v1.0 à v1.3.0.

### 2026-09-26 — `v1.3.0`

**Nota**

- Terceiro tipo de conteúdo: **Nota**, documento sem pai nem filhos, fora da árvore normal, com bloco próprio "Notas" na barra lateral (favoritas primeiro, depois mais recentes; filtros de tag/favorito)
- API `POST /api/notes` (idempotente por `idempotency_key`, `created_at`/`updated_at` honrados só via Bearer), `GET`/`PATCH /api/notes/{id}`, `GET /api/notes`; Bearer `PKD_IMPORT_TOKEN` ou sessão
- Conversão só de ida: `POST /api/notes/{id}/convert` para Documento (posição na árvore) ou Memória (Data da Memória, ID `MEM-…`); arrastar a Nota para a árvore ou para o bloco MC dispara a conversão na interface
- "+ Nova Nota" pede só o título e abre o editor completo; ícone padrão `bx-sticky-note`
- Migração aditiva (`is_note`, `note_key` em `documents`, sem backfill)
- As 74 notas ativas do app Notas foram migradas (homologação e produção); o app Notas foi desligado

**Correções**

- `/healthz` prendia a única conexão do banco (`QueryRow().Err()` sem `Scan`); depois da primeira checagem o servidor inteiro parava de responder
- O bloco Notas perdia o filtro de tag/favoritos ao recarregar depois de renomear, arquivar ou mandar para a lixeira

### 2026-09-24

**Memória Cronológica (MC)**

- Nova árvore Ano → Mês → Dia no menu lateral para **Memórias**: documentos posicionados pela Data da Memória (só o ano é obrigatório; hora exata ou Período opcionais)
- ID público estável `MEM-AAAA[-MM[-DD[T<HH>[MM]]]]-SUFIXO6`; corrigir a data não muda o ID ([ADR-007](docs/adr/007-id-publico-de-memoria.md))
- API `POST /api/memories` (idempotente por `idempotency_key`), `GET`/`PATCH /api/memories/{MEM-id}`; Bearer `PKD_IMPORT_TOKEN` ou sessão
- "+ Nova Memória" na interface; Data da Memória e ID copiável no editor
- Migração aditiva (colunas e índices novos em `documents`, sem backfill)
- Prompt para a Skill do Hermes em [`docs/promptHermes.md`](docs/promptHermes.md)

---

### 2026-07-28

**Busca híbrida por fusão RRF — fim do seletor de modo**

- `GET /api/tree?q=…` passa a rodar sempre os dois recuperadores (léxico via FTS5+LIKE, semântico via embeddings Gemini) e funde os resultados por **Reciprocal Rank Fusion** (`k=60`); sem `GEMINI_API_KEY` a perna semântica fica vazia e a fusão degrada exatamente para a ordem léxica — sem `503`, sem seletor de modo
- Removido o `<select>` "Léxica | Semântica" da topbar e os stores `searchMode`/`semanticAvailable` — busca sempre única e automática
- Piso semântico reduzido de 0.45 para 0.30 e top-k de 50 para 100 (o RRF já pondera por posição de rank, não por corte rígido de similaridade)
- Ver [ADR-002](docs/adr/002-hybrid-search-rrf-fusion.md) para a decisão completa

---

### 2026-06-10

**Sessão persistente e restauração do último documento**

- Timeout de inatividade da sessão aumentado de 60 min para 30 dias (43200 min) — usuário permanece logado entre sessões do browser sem precisar re-autenticar. Variável `PKD_SESSION_IDLE_MINUTES` ainda permite sobrescrever o valor em produção
- Último documento visitado salvo em `localStorage` a cada navegação; restaurado automaticamente ao abrir a ferramenta quando a URL não possui hash específico
- Home (`/`) não é salvo como "último estado" — navegação intencional à raiz nunca polui o restore

---

### 2026-06-09

**Títulos de documentos únicos**

- Títulos funcionam como identificadores nas relações entre documentos — duplicatas passam a ser bloqueadas no nível do banco (índice `UNIQUE` parcial) e da API (HTTP 409)
- Ao tentar salvar um título já existente, diálogo informa o conflito e oferece botão para navegar ao documento existente
- Documentos existentes com títulos duplicados detectados e corrigidos na migração

---

### 2026-06-08

**Navegação por histórico de documentos**

- Botões ← e → na barra superior (desktop) navegam pelo histórico de documentos visitados na sessão atual
- Atalhos de teclado: `Alt+←` (voltar) e `Alt+→` (avançar) — funcionam em qualquer view
- Histórico em memória: preservado durante a sessão, não persiste entre recarregamentos de página

---

### 2026-06-06

**Filtro na Graph View**

- Campo de filtro da barra superior passa a atuar também na visualização em grafo
- Nós que não correspondem ao texto filtrado são ocultados; arestas de vizinhos diretos dos nós visíveis são mantidas para preservar contexto de conexões

---

### 2026-06-07

**Links inline no editor (`[Título]`)**

- Digite `[` no editor para ativar autocomplete de documentos internos com busca FTS5 em tempo real
- Selecionar um resultado substitui o texto digitado por um chip de link clicável (`docLink` inline node)
- Clicar no chip navega para o documento vinculado (`#/doc/{id}`)
- Links bidirecionais: sincronizados automaticamente na tabela `document_links` a cada save (parser HTML existente via `data-doc-link`)
- Export Markdown: chips renderizam como `[Título do Documento]`

---

### 2026-06-01

**Importar imagens externas como attachments**

- Ao colar conteúdo de outros sites ("corta-e-cola"), imagens hospedadas externamente (`<img src="https://...">`) podem ser convertidas em attachments internos
- **No editor**: botão `🌐⬇` aparece na barra de ferramentas quando o documento contém imagens externas. Desabilitado durante a operação (evita duplo-clique); desaparece imediatamente após importação completa; exibe resultado inline ("N importada(s) / N falhou") por 5 s
- **Na Administração → Arquivos**: nova seção "Imagens externas" lista todos os documentos afetados com contagem de imagens por documento. Botão "Importar" por linha; se o documento estiver aberto no editor, o conteúdo é sincronizado automaticamente sem recarregar a página
- Endpoints: `POST /api/documents/{id}/attachments/from-url` (editor), `GET /api/admin/external-images`, `POST /api/admin/documents/{id}/import-external-images`
- Segurança: fetch server-side protegido contra SSRF com bloqueio de IPs privados, loopback e metadata (169.254.x) via `net.Dialer.Control` pós-DNS

---

### 2026-05-29

**Gerenciador de arquivos órfãos em Administração → Arquivos**

- Botão "🔍 Verificar Órfãos" ao lado de "↻ Atualizar" na aba Arquivos carrega a lista de arquivos no disco sem registro no banco (órfãos de uploads com falha ou exclusões incompletas)
- Cada arquivo órfão exibe nome, tamanho, botão "⬇ Baixar" (download individual) e "🗑 Eliminar" (exclusão com confirmação)
- Endpoints: `GET /api/admin/attachments/orphans` retorna lista completa com tamanhos; `GET /api/admin/attachments/orphans/download?key=…` faz download; `DELETE /api/admin/attachments/orphans/item?key=…` elimina
- Segurança: download e delete verificam que a chave é de fato um órfão antes de agir
- Aba Limpeza: passa a fazer apenas `VACUUM` (gerenciamento de órfãos movido para Arquivos)

---

### 2026-05-28

**Histórico de versões de documentos**

- Snapshot automático do conteúdo (título + corpo + ícone) a cada save, com dedup SHA-256 — saves idênticos não geram versão
- Retenção padrão: 50 versões por documento; configurável em **Administração → Configurações → Versões**
- Botão `⏱` na barra de ações do documento abre dialog de histórico: lista versões com data/hora, preview do conteúdo, restauração com confirmação
- Excluir versão individual: ícone de lixeira por entrada (aparece no hover), com confirmação
- Endpoints: `GET /api/documents/:id/versions`, `GET /api/documents/:id/versions/:vid`, `POST /api/documents/:id/versions/:vid/restore`, `DELETE /api/documents/:id/versions/:vid`
- Nova tabela: `document_versions` (CASCADE ao excluir o documento, indexada por doc+id DESC)
- Admin → Configurações: campo numérico para `versions.max_per_doc` (validado 1–10000)

**Reconciliação S3 ↔ DB** (fix em Administração → Storage)

- Novo botão "Reconciliar S3 ↔ DB": varre o bucket S3, identifica arquivos com `storage_location` incorreto no banco (comum após restore de backup do banco sem os arquivos S3) e corrige sem mover arquivos
- Migração agora expõe `total_found` além de `copied` — quando `total_found=0` a UI sugere usar o reconcile antes de migrar
- Endpoint: `POST /api/admin/storage/reconcile`

---

### 2026-05-21

**Mobile master-detail**

- Interface mobile (≤ 640 px) redesenhada: tela-lista com topbar de 2 linhas (ícones de ação na primeira linha, campo de busca largo na segunda) e árvore de documentos ocupando a tela inteira
- Documentos, grafo, calendário e admin abrem em tela-detalhe com botão ← na topbar para voltar à lista
- Drawer hambúrguer removido (padrão master-detail torna-o redundante)
- Desktop (≥ 641 px) inalterado

**Favoritar da barra de ações**

- Botão ⭐ adicionado à barra de ações do documento (entre "Copiar link" e "Trancar")
- Alterna favorito diretamente no documento aberto; sincroniza automaticamente com a árvore lateral

---

### 2026-05-18

**Backup e restauração de anexos com backend S3** (feature 005)

- **Backup assíncrono S3** — novo endpoint `POST /api/admin/storage/backup-start` gera ZIP no próprio bucket via streaming multipart (`io.Pipe` + `manager.Uploader`), sem usar disco da instância. URL pré-assinada para download direto (TTL 15 min, re-gerável). Job tracking com polling de progresso.
- **Restauração assíncrona cross-backend** — `POST /api/admin/storage/restore-start` aceita o ZIP gerado pela aplicação. ZIP de produção (S3) pode ser restaurado em desenvolvimento (local) e vice-versa. Backend S3 usa Range GETs (`io.ReaderAt`) para evitar disco; backend local usa temp file.
- **Manifesto interno** com SHA256 como chave lógica — dedup natural no ZIP, fan-out automático no restore quando múltiplas linhas de `attachments` compartilham conteúdo.
- **Integridade verificada por entrada** — hash mismatch reportado sem abortar restauração; entradas órfãs ignoradas e listadas.
- **3 modos de conflito** no restore: `overwrite` (padrão), `keep`, `abort`.
- **Sweep automático** no startup remove ZIPs temporários órfãos com idade > 24h em `_backup-tmp/`.
- **Single-in-flight por backend** com `BackupJobManager` (mutex + LRU 50, `ErrJobInFlight` → 409).
- **Backfill SHA256** automático para linhas históricas sem hash, executado durante o backup via `io.TeeReader`.
- **IAM**: novas ações necessárias `s3:DeleteObjects` (sweep) e `s3:AbortMultipartUpload`.

Tests: 20 unit tests novos (manifest, jobs, writer, reader, fan-out, on_conflict modes, hash mismatch, in-place, per-entry failure isolation). Documentação completa em [`docs/operations.md`](docs/operations.md).

---

### 2026-05-09

**Editor**
- Breadcrumb de hierarquia abaixo do título: ancestrais clicáveis via CTE recursiva no backend; navegue para qualquer nível da hierarquia com um clique

---

### 2026-05-08

**Armazenamento S3**
- Backend S3 (AWS SDK v2, SSE-S3, Intelligent-Tiering) com interface `storage.Backend` e injeção de dependência
- Migração Local → S3 com verificação SHA256 por arquivo; processo idempotente e seguro para re-execução
- Painel de administração: teste de conexão, migração, ativação de backend e limpeza da origem
- Novas variáveis: `PKD_S3_BUCKET`, `PKD_S3_REGION`, `PKD_S3_PREFIX`, `PKD_S3_ACCESS_KEY_ID`, `PKD_S3_SECRET_ACCESS_KEY`

**Backup de anexos**
- Download ZIP de todos os anexos do backend local (`GET /api/admin/storage/backup-attachments`)
- Restauro via ZIP (`POST /api/admin/storage/restore-attachments`) — migração entre instâncias sem rsync/SCP

---

### 2026-05-03

**Graph View**
- Hierarquia pai/filho visualizada como arestas tracejadas com cor de destaque (`--accent`)
- Toggles independentes: **Hierarquia**, **Links entre docs**, **Relações com tags** — oculta/exibe nós e arestas sem reiniciar a simulação de força
- Filtro de nós por tipo de relação: ao ativar um toggle, apenas documentos com aquele tipo de relação aparecem (a menos que "Todos os docs" esteja ativo)
- Cores distintas por tipo de aresta: azul (links), rosa (tags), accent tracejado (hierarquia)

---

### 2026-05-02

**Arquivamento**
- Arquivar/desarquivar via ícone na barra do editor (sempre visível, como o cadeado)
- Arquivar pai cascateia recursivamente para todos os filhos; auto-tranca ao arquivar
- Desarquivar pai cascateia para todos os filhos recursivamente
- Documento arquivado pode ser editado normalmente se destrancado individualmente
- Auto-save desativado para documentos trancados

**Links entre documentos**
- Relações passam a ser **simétricas e sem direção**: ambos os documentos exibem a mesma lista única de "Relacionados", sem distinção entre "Notas relacionadas" e "Referenciado por"

**Graph View**
- `edge_type` separado em `link` e `tag` no backend, preparando suporte a toggles de visibilidade

**Admin**
- Tabela de gerenciamento de links externos na aba Links (responsiva ao espaço disponível)

---

### 2026-04-21

**Integração com Notas**
- Endpoint `POST /api/import` autenticado via Bearer token (`PKD_IMPORT_TOKEN`); cria documento com conteúdo HTML, tags da nota de origem e tag `notas`; desativado quando a variável não está configurada
- CSRF middleware atualizado para ignorar requisições com `Authorization: Bearer` — chamadas server-to-server não são vulneráveis a CSRF e não precisam de cookie

**Árvore lateral**
- Filtro unificado: campo de busca integrado à árvore, substituindo os dois controles anteriores (busca e filtro separados)
- Ícones Boxicons para cada documento: seletor dinâmico com busca por nome; ícone de pasta atribuído automaticamente a documentos com filhos
- Estado expandido/colapsado da árvore persistido no `localStorage` entre sessões

**Editor**
- Modo foco abre o editor em uma janela separada (popup) sem a interface principal; conteúdo sincronizado de volta ao fechar

**CI/CD**
- Workflow GitHub Actions adicionado: build e push automático de `ghcr.io/edalcin/pkd:latest` a cada push no `main`

---

### v1.0 — 2026-04-19

Primeira versão estável e completa do PKD.

**Editor**
- Redimensionamento de imagens inline por alça de arrastar
- Exportação de documentos como Markdown (`.md`) com download direto no browser
- Correção de race condition que causava documento vazio ao navegar rapidamente entre documentos
- Prevenção de conflito de versão espúrio causado por saves concorrentes no auto-save

**Organização**
- Reordenação manual de documentos por drag-and-drop na árvore lateral
- Ordenação A-Z e cronológica na árvore
- Filtro por documentos favoritos (⭐)
- Marcar/desmarcar documentos como favoritos

**Compartilhamento**
- Redesign da view pública de documentos compartilhados
- `PKD_BASE_URL` para geração correta de links atrás de proxy reverso

**Segurança**
- Sanitização de URLs relativas no HTML (correção de regressão)
