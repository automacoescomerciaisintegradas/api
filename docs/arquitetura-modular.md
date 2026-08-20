# Arquitetura Modular — API iau2 v2.0

> Atualizado em julho de 2026.

---

## Visão geral

A API iau2 é um backend Go monolítico organizado em camadas (config → HTTP → módulos → storage), com proxy reverso para a API legada e dois frontends servidos como arquivos estáticos.

```mermaid
graph LR
    Client([Cliente]) --> Traefik[Traefik]
    Traefik --> Server["server.go (ServeMux)"]
    Server --> Instance[instanceHandler]
    Server --> Message[messageHandler]
    Server --> Group[groupHandler]
    Server --> Settings[settingsHandler]
    Server --> Proxy[proxyHandler]
    Server --> Static[Arquivos estáticos]
```

---

## Entrypoint

- `cmd/api-iau2/main.go` → carrega configuração, cria o servidor HTTP e inicia o listener.

---

## Config

- `internal/config/config.go` → lê todas as variáveis de ambiente e preenche a struct `Config`.

| Variável | Descrição |
|---|---|
| `APP_NAME` | Nome da aplicação |
| `PORT` | Porta HTTP |
| `PUBLIC_URL` | URL pública da API |
| `API_KEY` | Chave de autenticação |
| `DB_PATH` | Caminho do banco SQLite principal |
| `SESSIONS_DB_PATH` | Caminho do banco de sessões WhatsApp |
| `SITE_DIR` | Diretório do novo frontend (`web/`) |
| `LEGACY_DIR` | Diretório do frontend legado (`public/`) |
| `LEGACY_API_URL` | URL da API legada |
| `LEGACY_API_HOST` | Host header para proxy legado |
| `LEGACY_API_KEY` | Chave da API legada |
| `LEGACY_CRM_URL` | URL do CRM legado |

---

## HTTP

- `internal/http/server.go` — cria `http.ServeMux`, registra todas as rotas e serve arquivos estáticos (291 linhas).
- Middleware de logger registra todas as requisições.

---

## Módulos

### instance — `internal/modules/instance/`

CRUD de instâncias WhatsApp: create, list, connectionState, logout, delete, pairPhone, SIP, webhook, update.

- Usa **LegacyAdapter** (`HTTPClient`) para operações que precisam do backend legado (create, logout, etc.).
- Usa **SQLite InstanceStore** para leituras locais.

### message — `internal/modules/message/`

Envio de mensagens via proxy para o backend legado:

- `sendText`, `sendWhatsAppAudio`, `sendMedia`
- `resolve-links` para canais

### group — `internal/modules/group/`

Listagem de grupos via proxy.

### proxy — `internal/modules/proxy/`

Catch-all para rotas `/v1/*` e `/api/*` não tratadas por módulos específicos.

- Roteia para `LEGACY_API_URL` (com spoofing do header Host) ou `LEGACY_CRM_URL`.

### settings — `internal/modules/settings/`

Configurações do sistema com leitura/escrita em SQLite:

- AI / OpenAI / Ollama
- MercadoPago
- Evolution
- N8N
- Company
- Call Agent
- Webhook

---

## Common

| Pacote | Responsabilidade |
|---|---|
| `internal/common/storage/sqlite/` | SQLite store (`InstanceStore`) |
| `internal/common/legacy/` | `HTTPClient` para proxy com a API legada |

---

## Frontend

### Novo frontend — `web/` (SiteDir)

32 arquivos incluindo home, dashboard, manager, CRM, docs, instâncias, settings, etc.

### Frontend legado — `public/` (LegacyDir)

27 arquivos HTML + diretórios `assets/` e `js/`.

### Cadeia de fallback

```
Rota explícita → arquivo em SiteDir → SiteDir .html → arquivo em LegacyDir → LegacyDir .html → 404
```

---

## Banco de dados

### `data.db` — SQLite principal (16 tabelas)

| Tabela | Domínio |
|---|---|
| `instances` | Instâncias WhatsApp |
| `users` | Usuários |
| `plans` | Planos |
| `subscriptions` | Assinaturas |
| `tickets` | Tickets de suporte |
| `payments` | Pagamentos |
| `automation_rules` | Regras de automação |
| `automation_actions` | Ações de automação |
| `automation_executions` | Execuções de automação |
| `leads` | Leads |
| `enterprise_leads` | Leads enterprise |
| `free_trial_usages` | Uso de trial gratuito |
| `hourly_stats` | Estatísticas horárias |
| `daily_stats` | Estatísticas diárias |
| `session_metrics` | Métricas de sessão |
| `instance_stats` | Estatísticas por instância |

### `sessions.db` — Sessões WhatsApp

Tabelas do whatsmeow para persistência de conexão WhatsApp.

---

## Infraestrutura

| Componente | Detalhes |
|---|---|
| **Orquestração** | Docker Swarm — 3 services (`whatsmiau2_whatsmiau2`, `whatsmiau2_redis`, `whatsmiau2_web`) |
| **Reverse proxy** | Traefik — `Host(`api.automacoescomerciais.com.br`)` → porta 8085 |
| **Cache** | Redis 7 Alpine |
| **Volume** | `whatsmiau2_whatsmiau2-data` → `/app/data` |

---

## Direção de evolução

| # | Área | Status |
|---|---|---|
| 1 | Instâncias e pareamento | ✅ Consolidado |
| 2 | Envio de mensagens e mídia | ✅ Via proxy |
| 3 | Settings / AI | ✅ Implementado |
| 4 | CRM / Leads | 🔄 Via proxy |
| 5 | Webhooks e eventos | 🔄 Parcialmente via proxy |
| 6 | Automação / workflows | 🔄 Via proxy |
| 7 | Frontend | 🔄 Migração em andamento de `public/` → `web/` |
