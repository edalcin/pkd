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
