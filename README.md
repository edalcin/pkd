<p align="center">
  <img src="docs/pkd300.png" alt="Ícone do PKD: um cérebro formado por documentos conectados" width="140">
</p>

<h1 align="center">PKD</h1>

<p align="center">
  <strong>Tudo o que você sabe, em um lugar só seu.</strong><br>
  Personal Knowledge Database: sua base de conhecimento pessoal, auto-hospedada.
</p>

<p align="center">
  <a href="https://github.com/edalcin/pkd/actions/workflows/build-and-publish.yml"><img src="https://github.com/edalcin/pkd/actions/workflows/build-and-publish.yml/badge.svg?branch=main" alt="Situação da CI"></a>
  <img src="https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white" alt="Go 1.25">
  <img src="https://img.shields.io/badge/Svelte-5-FF3E00?logo=svelte&logoColor=white" alt="Svelte 5">
  <img src="https://img.shields.io/badge/SQLite-FTS5-003B57?logo=sqlite&logoColor=white" alt="SQLite com FTS5">
  <a href="#instalar"><img src="https://img.shields.io/badge/Docker-ghcr.io-2496ED?logo=docker&logoColor=white" alt="Imagem Docker no ghcr.io"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/licen%C3%A7a-MIT-2EA44F" alt="Licença MIT"></a>
</p>

<p align="center">
  <a href="#o-que-ele-faz">Recursos</a> ·
  <a href="#instalar">Instalar</a> ·
  <a href="#variáveis-de-ambiente">Configurar</a> ·
  <a href="#arquitetura">Arquitetura</a> ·
  <a href="#compilar">Compilar</a> ·
  <a href="docs/manual.md">Manual</a>
</p>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/imagens/visao-escuro.png">
  <img src="docs/imagens/visao-claro.png" alt="Documento aberto no PKD, com a árvore à esquerda, o texto com diagrama e tabela no centro e as associações à direita">
</picture>

O PKD guarda documentos, notas rápidas e memórias em um único arquivo SQLite, no seu servidor. É feito para uma pessoa: uma senha mestra, um container e nenhum serviço externo obrigatório.

Para começar, [suba o container](#instalar) e abra o navegador. No celular, ele também pode ser instalado como aplicativo.

## O que ele faz

### Três formas de guardar

| Tipo | Para quê | Onde fica |
|---|---|---|
| **Documento** | Conteúdo que cresce e se organiza em hierarquia, sem limite de níveis. | Árvore da barra lateral |
| **Nota** | Um texto curto: um endereço, uma lista, uma ideia. | Mural de Notas |
| **Memória** | Algo que aconteceu em uma data: um almoço, uma viagem, uma consulta. | Memória Cronológica |

Os três usam o mesmo editor, a mesma busca, as mesmas tags e os mesmos anexos. Uma Nota pode virar Documento ou Memória: basta arrastá-la.

### Escreva e conecte

O editor tem títulos, listas, tabelas, código, imagens redimensionáveis e diagramas Mermaid. Digite `[` para criar um link para outro documento. As relações valem nos dois sentidos e aparecem no painel ao lado, com os subdocumentos, os arquivos e os links externos.

### Mural de Notas

Todas as notas em cards, com as favoritas primeiro. Os filtros de tag e de favoritos da barra lateral também valem aqui.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/imagens/notas-escuro.png">
  <img src="docs/imagens/notas-claro.png" alt="Mural de Notas com oito cards, alguns com miniatura de imagem">
</picture>

### Memória Cronológica

Só o ano é obrigatório. Mês, dia, hora ou período do dia entram quando você souber, e uma memória pode durar vários dias. Navegue pela árvore de anos ou pelo calendário.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/imagens/memorias-escuro.png">
  <img src="docs/imagens/memorias-claro.png" alt="Calendário de Memórias em dezembro, com três memórias do dia 18 e a árvore de anos na barra lateral">
</picture>

### Veja as conexões

O grafo mostra a hierarquia, os links e as tags. Ligue e desligue cada tipo de relação, filtre pelo texto e clique em um documento para abri-lo. Com uma chave do Gemini, o modo **Semântico** aproxima documentos de conteúdo parecido e os agrupa em comunidades.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/imagens/grafo-escuro.png">
  <img src="docs/imagens/grafo-claro.png" alt="Grafo com documentos, tags e as relações entre eles">
</picture>

### No computador e no celular

<table>
  <tr>
    <th width="50%">Lista e busca</th>
    <th width="50%">Leitura e edição</th>
  </tr>
  <tr>
    <td align="center"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/imagens/celular-lista-escuro.png">
  <img src="docs/imagens/celular-lista-claro.png" alt="Lista de documentos do PKD na tela de um celular" width="300">
</picture></td>
    <td align="center"><picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/imagens/celular-doc-escuro.png">
  <img src="docs/imagens/celular-doc-claro.png" alt="Documento aberto na tela de um celular" width="300">
</picture></td>
  </tr>
</table>

Instale como PWA, envie links de outros aplicativos pelo menu de compartilhamento e releia sem conexão os documentos que já abriu.

### E mais

| Área | Recursos |
|---|---|
| **Busca** | Texto completo em títulos, corpo, tags e links. Com o Gemini, também por significado, na mesma lista. |
| **Chat** | Pergunte ao seu acervo e receba a resposta com os documentos consultados. Requer o Gemini. |
| **Histórico** | Cada gravação com mudança gera uma versão, que você pode ver e restaurar. |
| **Organização** | Tags coloridas, favoritos, ícones por documento, arquivamento e lixeira. |
| **Arquivos** | Imagens, PDF, áudio e vídeo abrem no próprio PKD. Ficam no disco ou no Amazon S3. |
| **Markdown** | Importe e exporte documentos em `.md`. |
| **Compartilhamento** | Links públicos, somente leitura, que você revoga quando quiser. |
| **Proteção** | Documentos cifrados com AES-256-GCM e 2FA por e-mail, com o Amazon SES. |
| **Backup** | Baixe e restaure o banco e os anexos pela tela de Administração. |
| **Agentes** | [API com token](docs/manual.md#api-para-agentes-hermes) para criar Documentos, Notas e Memórias. |
| **Aparência** | Tema claro ou escuro. |

O [Manual](docs/manual.md) explica cada recurso.

> [!NOTE]
> A busca por significado, o Chat e o grafo semântico enviam o texto dos seus documentos à API do Google Gemini. Sem `GEMINI_API_KEY`, nada é enviado e o resto funciona normalmente. Um documento fica de fora enquanto estiver protegido.

## Instalar

**Requisito:** Docker em uma máquina Linux x64 (`amd64`).

```bash
docker run -d \
  --name pkd \
  --restart unless-stopped \
  -p 8080:8080 \
  -v /caminho/pkd/db:/data/db \
  -v /caminho/pkd/attachments:/data/attachments \
  -e PKD_PASSWORD='SUBSTITUA_POR_UMA_SENHA_FORTE' \
  -e PKD_DB_PATH=/data/db/pkd.sqlite \
  -e PKD_ATTACHMENTS_PATH=/data/attachments \
  ghcr.io/edalcin/pkd:stable
```

Abra `http://localhost:8080` e digite a senha mestra.

**No UNRAID:** siga o [guia pela interface gráfica](UNRAID.md), sem terminal. No campo da imagem, use `ghcr.io/edalcin/pkd:stable`.

<details>
<summary>Com docker compose</summary>

```yaml
services:
  pkd:
    image: ghcr.io/edalcin/pkd:stable
    container_name: pkd
    restart: unless-stopped
    ports:
      - "8080:8080"
    environment:
      PKD_PASSWORD: ${PKD_PASSWORD:?PKD_PASSWORD is required}
      PKD_DB_PATH: /data/db/pkd.sqlite
      PKD_ATTACHMENTS_PATH: /data/attachments
      # Opcional: ativa as APIs para agentes
      PKD_IMPORT_TOKEN: ${PKD_IMPORT_TOKEN:-}
    volumes:
      - ./data/db:/data/db
      - ./data/attachments:/data/attachments
    healthcheck:
      test: ["/pkd", "-healthcheck"]
      interval: 30s
      timeout: 3s
      retries: 3
```

Em um arquivo `.env`, que nunca deve ser versionado:

```bash
PKD_PASSWORD=SUBSTITUA_POR_UMA_SENHA_FORTE
PKD_IMPORT_TOKEN=
```

</details>

<details>
<summary>Com HTTPS, atrás de um proxy reverso</summary>

O PKD não gerencia TLS. Encerre a conexão segura no proxy, por exemplo com o Caddy:

```caddy
pkd.exemplo.lan {
    reverse_proxy localhost:8080
}
```

Defina também `PKD_TRUST_PROXY_HEADERS=1` e `PKD_BASE_URL` com o endereço público, para que os links de compartilhamento saiam corretos.

</details>

| Tag da imagem | Conteúdo |
|---|---|
| `:stable` | Versão em produção. Recomendada. |
| `:v1.3.0` | Uma versão fixa. |
| `:edge` | Último commit da `main`. |

> [!IMPORTANT]
> O PKD não faz backup sozinho. Baixe o banco e os anexos em **Administração**, ou inclua as duas pastas no backup do servidor. Veja o [guia de operações](docs/operations.md).

## Variáveis de ambiente

Só três são obrigatórias: `PKD_PASSWORD`, `PKD_DB_PATH` e `PKD_ATTACHMENTS_PATH`.

<details>
<summary>Lista completa</summary>

| Variável | Obrigatória | Padrão | Descrição |
|---|---|---|---|
| `PKD_PASSWORD` | **sim** | — | Senha mestra (nunca armazenada, comparada apenas em memória) |
| `PKD_DB_PATH` | **sim** | — | Caminho do arquivo SQLite dentro do container |
| `PKD_ATTACHMENTS_PATH` | **sim** | — | Caminho do diretório de anexos dentro do container |
| `PKD_LISTEN_ADDR` | não | `:8080` | Endereço de escuta HTTP |
| `PKD_SESSION_IDLE_MINUTES` | não | `43200` | Minutos de inatividade até expirar a sessão (padrão ≈ 30 dias) |
| `PKD_MAX_IMAGE_MB` | não | `10` | Tamanho máximo de imagem inline (MB) |
| `PKD_MAX_ATTACHMENT_MB` | não | `100` | Tamanho máximo de arquivo anexado (MB) |
| `PKD_TRUST_PROXY_HEADERS` | não | `0` | Defina como `1` apenas atrás de proxy reverso confiável |
| `PKD_BASE_URL` | não | *(host da request)* | URL pública base para links de compartilhamento (ex: `https://pkd.exemplo.com/`) |
| `PKD_IMPORT_TOKEN` | não | *(desativado)* | Token secreto (Bearer) para as APIs de agentes: `POST /api/documents`, Memórias (`/api/memories`), Notas (`/api/notes`) e download de anexos de Notas e Memórias (`GET /api/attachments/{id}`). Se vazio, essas rotas aceitam só sessão de login. Gere com `openssl rand -hex 32` |
| `PKD_S3_BUCKET` | não | *(vazio)* | Nome do bucket S3; junto com `PKD_S3_REGION` habilita S3 como backend disponível |
| `PKD_S3_REGION` | não | *(vazio)* | Região AWS do bucket (ex: `us-east-1`) |
| `PKD_S3_PREFIX` | não | *(vazio)* | Prefixo de caminho dentro do bucket (ex: `pkd/attachments/`) |
| `PKD_S3_ACCESS_KEY_ID` | não | *(credenciais da instância)* | Access Key ID; se vazio, usa credenciais padrão da instância/IAM role |
| `PKD_S3_SECRET_ACCESS_KEY` | não | *(credenciais da instância)* | Secret Access Key correspondente |
| `GEMINI_API_KEY` | não | *(desativado)* | Chave de API Google Gemini, usada por três recursos: embeddings semânticos, **Chat com os documentos** e sugestão de nome de comunidade no Graph View. Sem ela o toggle **Semântico** no Graph View fica indisponível, o worker de embedding não roda, o ícone 💬 do Chat fica desabilitado (`POST /api/chat` → 503), e a busca da árvore lateral opera só com o léxico (RRF degrada automaticamente, nunca erro) |
| `PKD_EMBED_SWEEP_MINUTES` | não | `15` | Cadência do worker de embedding em background (minutos). O worker também dispara imediatamente ao criar/editar documentos |
| `SES_USERNAME` | não | *(desativado)* | Usuário SMTP do Amazon SES. Junto com `SES_PASSWORD`, `EMAIL_SENDER` e `EMAIL_2FA`, habilita o 2FA por e-mail no login (vinculado ao dispositivo) e a criptografia de documentos protegidos |
| `SES_PASSWORD` | não | *(desativado)* | Senha SMTP do Amazon SES |
| `EMAIL_SENDER` | não | *(desativado)* | Endereço `From:` do e-mail de código (precisa ser uma identidade verificada no SES) |
| `EMAIL_2FA` | não | *(desativado)* | Endereço que recebe todo código de 2FA (login e desbloqueio de documento) |
| `SES_HOST` | não | `email-smtp.us-east-1.amazonaws.com` | Host SMTP do Amazon SES |
| `SES_PORT` | não | `587` | Porta SMTP (STARTTLS) |

> ⚠️ **A chave de criptografia dos documentos protegidos é derivada de `PKD_PASSWORD`.** Trocar a senha mestra torna os documentos já protegidos indecifráveis — use **Desproteger** em cada um antes de rotacionar a senha.

</details>

## Arquitetura

Um único binário Go serve a API e a interface Svelte, embutida nele. Os dados ficam em um arquivo SQLite, e os anexos, em uma pasta ou no S3.

```mermaid
graph TD
    User(["👤 Usuário"]) -->|"HTTPS / Browser"| App
    Mobile(["📱 Mobile OS"]) -->|"PWA Share Target"| App
    Hermes(["🤖 Hermes"]) -->|"Bearer token<br/>/api/documents, /api/memories, /api/notes"| App

    subgraph Container ["🐳 Docker Container"]
        App["⚙️ Go HTTP Server<br/>(chi router · handlers · middleware)"]
        SPA["🌐 Svelte 5 SPA<br/>(TipTap v3 · D3.js · embutido no binário)"]
    end

    App --- SPA
    App -->|"SQL / modernc-sqlite"| DB[("🗄️ SQLite<br/>documents · document_links<br/>document_urls · attachments<br/>tags · shares · FTS5")]
    App -->|"storage.Backend"| Vol[("📂 Local Volume<br/>(padrão)")]
    App -.->|"storage.Backend (opcional)"| S3[("☁️ Amazon S3<br/>(PKD_S3_BUCKET)")]
```

Mais detalhes nos diagramas C4 de [contexto](docs/c4/context.md), [containers](docs/c4/container.md), [componentes](docs/c4/component.md) e [código](docs/c4/code.md), no [modelo de dados](docs/manual.md#modelo-de-dados) e nas [decisões de arquitetura](docs/adr/).

## Compilar

Requer Go 1.25 ou mais novo e Node.js 22 ou mais novo.

```bash
git clone https://github.com/edalcin/pkd.git
cd pkd

# Interface
cd frontend && npm ci && npm run build && cd ..

# Servidor, em http://localhost:8080
PKD_PASSWORD=devpassword \
PKD_DB_PATH=/tmp/pkd.sqlite \
PKD_ATTACHMENTS_PATH=/tmp/pkd-att \
go run ./cmd/pkd
```

Testes: `go test ./...`

Cada push na `main` testa o código e publica `:edge` e `:sha-<commit>`. Uma tag `vX.Y.Z` promove a imagem daquele commit a `:stable`, sem recompilar. O processo está em [branches e ambientes](docs/branching-and-environments.md).

## Documentação

- [Manual](docs/manual.md): todos os recursos, as APIs e o modelo de dados.
- [Instalação no UNRAID](UNRAID.md): passo a passo pela interface gráfica.
- [Operações](docs/operations.md): atualização, promoção e backup.
- [Segurança](docs/security.md): controles existentes e o que eles não cobrem.
- [Glossário](docs/adr/glossary.md): termos do projeto.
- [Próximos passos](docs/proximosPassos.md): estado atual do trabalho.
- [Changelog](CHANGELOG.md): o que mudou em cada versão.

Encontrou um problema ou tem uma ideia? [Abra uma issue](https://github.com/edalcin/pkd/issues).

## Licença

[MIT](LICENSE) © 2026 Eduardo Dalcin

As telas deste README usam dados fictícios.
