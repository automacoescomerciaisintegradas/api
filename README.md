# API iau2 — WhatsMiau2

![Go](https://img.shields.io/badge/Go-1.25.0-00ADD8?logo=go&logoColor=white)
![Version](https://img.shields.io/badge/version-2.0.0-blue)
![License](https://img.shields.io/badge/license-private-red)
![Platform](https://img.shields.io/badge/deploy-Docker%20Swarm-2496ED?logo=docker&logoColor=white)
![Status](https://img.shields.io/badge/status-produção-brightgreen)

API backend do **WhatsMiau2** — plataforma de automação comercial integrada com WhatsApp via [whatsmeow](https://github.com/tulir/whatsmeow). Gerencia instâncias WhatsApp, envio de mensagens (texto, áudio, mídia), grupos, CRM, integrações com OpenAI, MercadoPago, SIP e mais.

- **URL pública:** <https://api.automacoescomerciais.com.br>
- **Porta padrão (local):** `3005` (env `PORT`)
- **Porta interna (container):** `8085`
- **Banco de dados:** SQLite em `/app/data/data.db`

---

## Sumário

- [Estrutura do Projeto](#estrutura-do-projeto)
- [Variáveis de Ambiente](#variáveis-de-ambiente)
- [Rotas da API](#rotas-da-api)
- [Páginas do Frontend](#páginas-do-frontend)
- [Tabelas do Banco de Dados](#tabelas-do-banco-de-dados)
- [Como Rodar Localmente](#como-rodar-localmente)
- [Deploy (Docker Swarm)](#deploy-docker-swarm)

---

## Estrutura do Projeto

```
api-iau2/
├── cmd/api-iau2/                          # Entrypoint do servidor
├── internal/
│   ├── config/                            # Configuração via env vars
│   ├── http/server.go                     # Servidor HTTP e registro de rotas
│   ├── common/
│   │   ├── storage/sqlite/                # Acesso ao banco SQLite
│   │   └── legacy/                        # Client HTTP para API legada
│   └── modules/
│       ├── instance/                      # CRUD de instâncias WhatsApp
│       ├── message/                       # Envio de mensagens (texto, áudio, mídia)
│       ├── group/                         # Listagem de grupos
│       ├── proxy/                         # Proxy genérico para rotas legadas
│       └── settings/                      # Configurações (OpenAI, MercadoPago, SIP, etc.)
├── web/                                   # Frontend novo (home, dashboard, instâncias, CRM, docs, etc.)
├── public/                                # Frontend legado preservado durante migração
├── artifacts/                             # Snapshots de banco extraídos do container antigo
└── docs/                                  # Documentação operacional e mapeamentos
```

---

## Variáveis de Ambiente

| Variável | Padrão | Descrição |
|---|---|---|
| `APP_NAME` | `API iau2` | Nome da aplicação |
| `PORT` | `3005` | Porta do servidor HTTP |
| `PUBLIC_URL` | `http://localhost:8085` | URL pública da API |
| `API_KEY` | `change-me` | Chave de autenticação da API |
| `DB_PATH` | `./artifacts/data.db` | Caminho do banco SQLite principal |
| `SESSIONS_DB_PATH` | `./artifacts/sessions.db` | Caminho do banco de sessões WhatsApp |
| `SITE_DIR` | `./web` | Diretório do frontend novo |
| `LEGACY_DIR` | `./public` | Diretório do frontend legado |
| `LEGACY_API_URL` | `https://127.0.0.1` | URL da API legada (proxy) |
| `LEGACY_API_HOST` | `api.automacoescomerciais.com.br` | Host header para proxy legado |
| `LEGACY_API_KEY` | — | Chave de autenticação da API legada |
| `LEGACY_CRM_URL` | `http://127.0.0.1:4002` | URL do CRM legado |

---

## Rotas da API

### Health & Info

| Método | Rota | Descrição |
|---|---|---|
| `GET` | `/healthz` | Health check |
| `GET` | `/health` | Health check (alias) |
| `GET` | `/api/info` | Informações da API |

### Instâncias (v1)

| Método | Rota | Descrição |
|---|---|---|
| `GET` | `/v1/instance/fetchInstances` | Listar instâncias |
| `POST` | `/v1/instance/create` | Criar instância |
| `GET` | `/v1/instance/connectionState/:name` | Estado da conexão |
| `POST` | `/v1/instance/logout/:name` | Desconectar instância |
| `DELETE` | `/v1/instance/delete/:name` | Remover instância |

### Instâncias (legacy /api)

| Método | Rota | Descrição |
|---|---|---|
| `GET` | `/api/instance/fetchInstances` | Listar instâncias |
| `POST` | `/api/instance/create` | Criar instância |
| `GET` | `/api/instance/connectionState/:name` | Estado da conexão |
| `POST` | `/api/instance/logout/:name` | Desconectar instância |
| `POST` | `/api/instance/pairPhone/:name` | Parear via código telefônico |
| `GET` | `/api/chat/instances` | Listar instâncias (chat) |
| `GET` | `/api/instance/sip/:name` | Configuração SIP |
| `POST` | `/api/instance/sip/:name/setup` | Configurar SIP |
| `GET` | `/api/instance/webhook/:name` | Webhook da instância |
| `PUT` | `/api/instance/update/:name` | Atualizar instância |

### Mensagens

| Método | Rota | Descrição |
|---|---|---|
| `POST` | `/v1/message/sendText/:instance` | Enviar texto |
| `POST` | `/v1/message/sendWhatsAppAudio/:instance` | Enviar áudio |
| `POST` | `/v1/message/sendMedia/:instance` | Enviar mídia |
| `POST` | `/api/iau2-api/send-text` | Enviar texto (legacy) |
| `POST` | `/api/iau2-api/send-media` | Enviar mídia (legacy) |
| `POST` | `/api/iau2-api/channels/resolve-links` | Resolver links de canais |

### Grupos

| Método | Rota | Descrição |
|---|---|---|
| `GET` | `/v1/group/list/:instance` | Listar grupos da instância |

### Settings / AI

| Método | Rota | Descrição |
|---|---|---|
| `GET` | `/api/settings/all` | Todas as configurações |
| `POST` | `/api/settings/golang` | Salvar config Golang |
| `POST` | `/api/settings/golang/test` | Testar config Golang |
| `POST` | `/api/settings/evolution` | Salvar config Evolution |
| `POST` | `/api/evolution/test` | Testar config Evolution |
| `POST` | `/api/settings/mercadopago` | Salvar config MercadoPago |
| `POST` | `/api/settings/mercadopago/test` | Testar config MercadoPago |
| `POST` | `/api/settings/openai` | Salvar config OpenAI |
| `POST` | `/api/settings/openai/test` | Testar config OpenAI |
| `GET` | `/api/settings/openai/ollama/models` | Listar modelos Ollama |
| `POST` | `/api/settings/webhook/test` | Testar webhook |
| `POST` | `/api/settings/n8n` | Salvar config n8n |
| `POST` | `/api/settings/company` | Salvar dados da empresa |
| `GET\|POST` | `/api/settings/call-agent` | Config do agente de chamadas |
| `GET` | `/api/webhook/mercadopago/info` | Info webhook MercadoPago |
| `GET\|POST` | `/api/ai/agent-config` | Configuração do agente IA |
| `POST` | `/api/ai/test` | Testar agente IA |

### Proxy (catch-all)

Rotas não implementadas são redirecionadas automaticamente:

| Padrão | Destino |
|---|---|
| `/v1/*` | `LEGACY_API_URL` |
| `/api/*` | `LEGACY_API_URL` ou `LEGACY_CRM_URL` |

---

## Páginas do Frontend

| Rota | Arquivo | Descrição |
|---|---|---|
| `/` | `home.html` | Página inicial |
| `/home` | `home.html` | Página inicial (alias) |
| `/dashboard` | `index.html` | Dashboard principal |
| `/manager` | `manager.html` | Gerenciador |
| `/docs`, `/docs.html` | `iau2-docs.html` | Documentação |
| `/instancias` | `instancias.html` | Gerenciar instâncias |
| `/containers` | `instancias.html` | Alias para instâncias |
| `/connections` | `connections.html` | Conexões |
| `/image` | `connections.html` | Alias para conexões |
| `/disparador` | `disparador.html` | Disparador de mensagens |
| `/groups` | `groups.html` | Grupos |
| `/channels` | `channels.html` | Canais |
| `/kanban` | `kanban.html` | Kanban |
| `/crm` | `crm.html` | CRM |
| `/webhooks` | `webhooks.html` | Webhooks |
| `/settings` | `settings.html` | Configurações |
| `/login` | `login.html` | Login |
| `/pairing` | `pairing.html` | Pareamento |
| `/architecture` | `architecture.html` | Arquitetura do sistema |

---

## Tabelas do Banco de Dados

O banco SQLite (`data.db`) contém **13+ tabelas**:

| Tabela | Descrição |
|---|---|
| `instances` | Instâncias WhatsApp registradas |
| `users` | Usuários do sistema |
| `plans` | Planos disponíveis |
| `subscriptions` | Assinaturas ativas |
| `tickets` | Tickets de suporte |
| `payments` | Pagamentos registrados |
| `automation_rules` | Regras de automação |
| `automation_actions` | Ações das automações |
| `automation_executions` | Execuções das automações |
| `leads` | Leads capturados |
| `enterprise_leads` | Leads empresariais |
| `free_trial_usages` | Uso de período gratuito |
| `hourly_stats` | Estatísticas por hora |
| `daily_stats` | Estatísticas diárias |
| `session_metrics` | Métricas de sessão |
| `instance_stats` | Estatísticas por instância |

---

## Como Rodar Localmente

### Pré-requisitos

- Go 1.25.0+
- SQLite3

### Executar

```bash
cd /root/api-iau2
go run ./cmd/api-iau2
```

O servidor estará disponível em `http://localhost:3005`.

### Variáveis úteis para desenvolvimento

```bash
export PORT=3005
export DB_PATH=./artifacts/data.db
export SESSIONS_DB_PATH=./artifacts/sessions.db
export API_KEY=dev-key
```

### Rodar como serviço (systemd)

```bash
cd /root/api-iau2
sudo bash ./scripts/install-systemd.sh
```

Comandos úteis:

```bash
systemctl status api-iau2
systemctl restart api-iau2
systemctl stop api-iau2
journalctl -u api-iau2 -n 100
```

---

## Deploy (Docker Swarm)

### Serviços

| Serviço | Imagem | Porta |
|---|---|---|
| `whatsmiau2_whatsmiau2` | `whatsmiau2:latest` | `8085` |
| `whatsmiau2_redis` | `redis:7-alpine` | `6379` |
| `whatsmiau2_web` | `whatsmiau2-web:latest` | — |

### Rede e Roteamento

- **Traefik rule:** `Host(\`api.automacoescomerciais.com.br\`)`
- **Volume:** `whatsmiau2_whatsmiau2-data` → `/app/data`

### Build e Deploy

```bash
# Build da imagem
docker build -t whatsmiau2:latest .

# Deploy no Swarm
docker stack deploy -c docker-compose.yml whatsmiau2
```

### Verificar serviços

```bash
docker service ls | grep whatsmiau2
docker service logs whatsmiau2_whatsmiau2 --tail 50
```

---

## Dependências Principais

| Pacote | Uso |
|---|---|
| [whatsmeow](https://github.com/tulir/whatsmeow) | Conexão com WhatsApp |
| `modernc.org/sqlite` | Banco de dados SQLite |
| `rs/zerolog` | Logging estruturado |
| `google/uuid` | Geração de UUIDs |

---

> **Versão 2.0.0** — Julho 2026
