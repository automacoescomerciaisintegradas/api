# Mapa de Rotas da API iau2 v2.0

> Atualizado em: Julho 2026
>
> Fonte: [`internal/http/server.go`](file:///root/api-iau2/internal/http/server.go)

Este documento lista **todas** as rotas registradas no servidor HTTP da API iau2.

## Legenda de Status

| Ícone | Status | Descrição |
|-------|--------|-----------|
| ✅ | Implementado | Handler próprio no código Go |
| 🔄 | Proxy | Encaminhado para backend legado (`LEGACY_API_URL` ou `LEGACY_CRM_URL`) |
| 📄 | Página estática | Serve arquivo HTML do frontend |

## Autenticação

As rotas de instância (`/v1/instance/*`, `/api/instance/*`) utilizam o header `apikey` para autenticação.

---

## 1. Configurações / IA (`settingsHandler`)

| Método | Rota | Handler | Status |
|--------|------|---------|--------|
| `GET` | `/api/settings/all` | `FetchAll` | ✅ Implementado |
| `POST` | `/api/settings/golang` | `SaveGolang` | ✅ Implementado |
| `POST` | `/api/settings/golang/test` | `TestGolang` | ✅ Implementado |
| `POST` | `/api/settings/evolution` | `SaveEvolution` | ✅ Implementado |
| `POST` | `/api/evolution/test` | `TestEvolution` | ✅ Implementado |
| `POST` | `/api/settings/mercadopago` | `SaveMercadoPago` | ✅ Implementado |
| `POST` | `/api/settings/mercadopago/test` | `TestMercadoPago` | ✅ Implementado |
| `POST` | `/api/settings/openai` | `SaveOpenAI` | ✅ Implementado |
| `POST` | `/api/settings/openai/test` | `TestOpenAI` | ✅ Implementado |
| `GET` | `/api/settings/openai/ollama/models` | `GetOllamaModels` | ✅ Implementado |
| `POST` | `/api/settings/webhook/test` | `TestWebhook` | ✅ Implementado |
| `POST` | `/api/settings/n8n` | `SaveN8N` | ✅ Implementado |
| `POST` | `/api/settings/company` | `SaveCompany` | ✅ Implementado |
| `GET` | `/api/settings/call-agent` | `GetCallAgent` | ✅ Implementado |
| `POST` | `/api/settings/call-agent` | `SaveCallAgent` | ✅ Implementado |
| `GET` | `/api/webhook/mercadopago/info` | `GetMpWebhookInfo` | ✅ Implementado |
| `GET` | `/api/ai/agent-config` | `GetAgentConfig` | ✅ Implementado |
| `POST` | `/api/ai/agent-config` | `SaveAgentConfig` | ✅ Implementado |
| `POST` | `/api/ai/test` | `TestAgent` | ✅ Implementado |

---

## 2. Instâncias V1 (`instanceHandler`)

> **Auth:** Header `apikey`

| Método | Rota | Handler | Status |
|--------|------|---------|--------|
| `GET` | `/v1/instance/fetchInstances` | `FetchInstances` | ✅ Implementado |
| `POST` | `/v1/instance/create` | `CreateInstance` | ✅ Implementado |
| `GET` | `/v1/instance/connectionState/:name` | `ConnectionState` | ✅ Implementado |
| `POST` | `/v1/instance/logout/:name` | `LogoutInstance` | ✅ Implementado |
| `DELETE` | `/v1/instance/delete/:name` | `DeleteInstance` | ✅ Implementado |

---

## 3. Instâncias /api (legacy) (`instanceHandler`)

> **Auth:** Header `apikey`

| Método | Rota | Handler | Status |
|--------|------|---------|--------|
| `GET` | `/api/instance/fetchInstances` | `FetchInstances` | ✅ Implementado |
| `POST` | `/api/instance/create` | `CreateInstance` | ✅ Implementado |
| `GET` | `/api/instance/connectionState/:name` | `LegacyConnectionState` | ✅ Implementado |
| `POST` | `/api/instance/logout/:name` | `LegacyLogoutInstance` | ✅ Implementado |
| `POST` | `/api/instance/pairPhone/:name` | `PairPhone` | ✅ Implementado |
| `GET` | `/api/chat/instances` | `FetchInstances` | ✅ Implementado |
| `GET` | `/api/instance/sip/:name` | `GetSIP` | ✅ Implementado |
| `POST` | `/api/instance/sip/:name/setup` | `SetupSIP` | ✅ Implementado |
| `GET` | `/api/instance/webhook/:name` | `GetWebhook` | ✅ Implementado |
| `PUT` | `/api/instance/update/:name` | `UpdateInstance` | ✅ Implementado |

---

## 4. Mensageria V1 (`messageHandler`)

| Método | Rota | Handler | Status |
|--------|------|---------|--------|
| `POST` | `/v1/message/sendText/:instance` | `ProxyMessage` | 🔄 Proxy |
| `POST` | `/v1/message/sendWhatsAppAudio/:instance` | `ProxyMessage` | 🔄 Proxy |
| `POST` | `/v1/message/sendMedia/:instance` | `ProxyMessage` | 🔄 Proxy |

---

## 5. Mensageria /api (`messageHandler`)

| Método | Rota | Handler | Status |
|--------|------|---------|--------|
| `POST` | `/api/iau2-api/send-text` | `ProxyMessage` | 🔄 Proxy |
| `POST` | `/api/iau2-api/send-media` | `ProxyMessage` | 🔄 Proxy |
| `POST` | `/api/iau2-api/channels/resolve-links` | `ResolveLinks` | ✅ Implementado |

---

## 6. Grupos (`groupHandler`)

| Método | Rota | Handler | Status |
|--------|------|---------|--------|
| `GET` | `/v1/group/list/:instance` | `ProxyGroup` | 🔄 Proxy |

---

## 7. Proxy catch-all (`proxyHandler`)

Rotas não interceptadas pelos handlers acima são encaminhadas para os backends legados.

| Padrão | Destino | Status |
|--------|---------|--------|
| `/v1/*` | `LEGACY_API_URL` | 🔄 Proxy |
| `/api/*` | `LEGACY_API_URL` ou `LEGACY_CRM_URL` | 🔄 Proxy |

---

## 8. Health & Info

| Método | Rota | Descrição | Status |
|--------|------|-----------|--------|
| `GET` | `/healthz` | Health check com status do banco de dados | ✅ Implementado |
| `GET` | `/health` | Health check simples | ✅ Implementado |
| `GET` | `/api/info` | Informações da aplicação (nome, URL pública, caminho do DB, `started_at`) | ✅ Implementado |

---

## 9. Assets estáticos

| Padrão | Descrição | Status |
|--------|-----------|--------|
| `/assets/*` | Assets do frontend legado | 📄 Página estática |
| `/js/*` | JavaScript do frontend legado | 📄 Página estática |

---

## 10. Páginas do Frontend

| Rota(s) | Arquivo servido | Status |
|---------|-----------------|--------|
| `/` | `home.html` | 📄 Página estática |
| `/dashboard`, `/dashboard.html` | `index.html` | 📄 Página estática |
| `/manager`, `/manager.html` | `manager.html` | 📄 Página estática |
| `/docs`, `/docs/`, `/docs.html` | `iau2-docs.html` | 📄 Página estática |
| `/instancias`, `/instancias/`, `/instancias.html` | `instancias.html` | 📄 Página estática |
| `/containers`, `/containers/` | `instancias.html` | 📄 Página estática |
| `/connections`, `/connections/`, `/connections.html` | `connections.html` | 📄 Página estática |
| `/image`, `/image/` | `connections.html` | 📄 Página estática |
| `/disparador`, `/disparador.html` | `disparador.html` | 📄 Página estática |
| `/groups`, `/groups.html` | `groups.html` | 📄 Página estática |
| `/channels`, `/channels.html` | `channels.html` | 📄 Página estática |
| `/kanban`, `/kanban.html` | `kanban.html` | 📄 Página estática |
| `/crm`, `/crm.html` | `crm.html` | 📄 Página estática |
| `/webhooks`, `/webhooks.html` | `webhooks.html` | 📄 Página estática |
| `/settings`, `/settings.html`, `/sistema` | `settings.html` | 📄 Página estática |
| `/login`, `/login.html` | `login.html` | 📄 Página estática |
| `/pairing`, `/pairing.html` | `pairing.html` | 📄 Página estática |
| `/home` | `home.html` | 📄 Página estática |
| `/architecture` | `architecture.html` | 📄 Página estática |

> [!NOTE]
> **Fallback:** Rotas não mapeadas tentam servir o arquivo com extensão `.html`. Se não encontrado, verifica o diretório legado. Caso contrário, retorna **404**.

---

## Resumo

| Categoria | Qtd. Rotas | Status principal |
|-----------|------------|------------------|
| Configurações / IA | 18 | ✅ Implementado |
| Instâncias V1 | 5 | ✅ Implementado |
| Instâncias /api (legacy) | 10 | ✅ Implementado |
| Mensageria V1 | 3 | 🔄 Proxy |
| Mensageria /api | 3 | ✅ / 🔄 Misto |
| Grupos | 1 | 🔄 Proxy |
| Proxy catch-all | 2 | 🔄 Proxy |
| Health & Info | 3 | ✅ Implementado |
| Assets estáticos | 2 | 📄 Estático |
| Páginas do Frontend | 20 | 📄 Estático |
| **Total** | **67** | — |
