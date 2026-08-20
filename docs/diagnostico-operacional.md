# Diagnóstico Operacional — API iau2 v2.0

> Atualizado em: 2026-07-18

## Serviço atual

| Campo | Valor |
|-------|-------|
| **Stack Docker Swarm** | `whatsmiau2` |
| **Serviço principal** | `whatsmiau2_whatsmiau2` (imagem `whatsmiau2:latest`) |
| **Serviço Redis** | `whatsmiau2_redis` (imagem `redis:7-alpine`) |
| **Serviço Web** | `whatsmiau2_web` (imagem `whatsmiau2-web:latest`) |
| **Porta interna** | `8085` (`GO_PORT`) |
| **URL pública** | `https://api.automacoescomerciais.com.br` (via Traefik) |
| **Volume de dados** | `whatsmiau2_whatsmiau2-data` → `/app/data` |

## Status dos serviços (2026-07-18)

| Serviço | Réplicas | Status |
|---------|----------|--------|
| `whatsmiau2_whatsmiau2` | 0/1 | ⚠️ Fora do ar |
| `whatsmiau2_redis` | 1/1 | ✅ Rodando |
| `whatsmiau2_web` | 0/1 | ⚠️ Fora do ar |

## Volumes Docker

| Volume | Conteúdo | Status |
|--------|----------|--------|
| `whatsmiau2_whatsmiau2-data` | `data.db` (SQLite principal) | ✅ Presente |
| `whatsmiau2_redis_data` | `dump.rdb` (Redis snapshot) | ✅ Presente |
| `whatsmiau2_whatsmiau2-redis` | Redis auxiliar | ✅ Presente |
| `whatsmiau2_data` | (vazio) | ⚠️ Vazio |

## Banco principal — `data.db`

### Tabelas (16)

| Tabela | Descrição |
|--------|-----------|
| `instances` | Instâncias WhatsApp |
| `users` | Usuários do sistema |
| `plans` | Planos de assinatura |
| `subscriptions` | Assinaturas ativas |
| `tickets` | Tickets de suporte |
| `payments` | Pagamentos |
| `automation_rules` | Regras de automação |
| `automation_actions` | Ações de automação |
| `automation_executions` | Execuções de automação |
| `leads` | Leads do CRM |
| `enterprise_leads` | Leads empresariais |
| `free_trial_usages` | Uso de trial gratuito |
| `hourly_stats` | Estatísticas por hora |
| `daily_stats` | Estatísticas diárias |
| `session_metrics` | Métricas de sessão |
| `instance_stats` | Estatísticas por instância |

### Schema da tabela `instances`

| Coluna | Tipo | Obrigatório | Default | Descrição |
|--------|------|-------------|---------|-----------|
| `id` | varchar(100) | PK | — | UUID da instância |
| `created_at` | datetime | — | — | Data de criação |
| `updated_at` | datetime | — | — | Última atualização |
| `deleted_at` | datetime | — | — | Exclusão lógica (soft-delete) |
| `name` | varchar(255) | ✅ | — | Nome amigável |
| `status` | varchar(50) | — | `disconnected` | Estado da conexão |
| `phone_number` | varchar(20) | — | — | Número WhatsApp |
| `profile_name` | varchar(255) | — | — | Nome do perfil |
| `profile_pic` | TEXT | — | — | URL da foto de perfil |
| `webhook_url` | TEXT | — | — | URL do webhook |
| `webhook_token` | varchar(255) | — | — | Token de autenticação do webhook |
| `s_ip_connection_id` | varchar(100) | — | — | ID de conexão SIP |
| `s_ip_host` | varchar(100) | — | — | Host SIP |
| `s_ip_user` | varchar(100) | — | — | Usuário SIP |
| `s_ip_password` | varchar(100) | — | — | Senha SIP |
| `s_ip_destination` | varchar(100) | — | — | Ramal de destino SIP |
| `last_seen` | datetime | — | — | Último sinal de vida |

### Instâncias registradas

| Nome | ID | Status | Telefone | Perfil | Webhook |
|------|----|--------|----------|--------|---------|
| `minha-instancia` | `3e6dc0b4-5b94-4d71-96d1-0b5ccd2193cd` | connected | 558894227586 | aci | `https://iau2.com.br/api/webhook/instance-status` |
| `aci` | `19d78169-23e5-4ea6-9610-edef2665ea0a` | connected | 558894227586 | aci | — |

## Banco de sessões — `sessions.db`

| Tabela | Registros |
|--------|-----------|
| `whatsmeow_device` | 2 |
| `whatsmeow_contacts` | 4.102 |
| `whatsmeow_lid_map` | 4.723 |
| `whatsmeow_sessions` | 87 |
| `whatsmeow_message_secrets` | 2.446 |

### Devices WhatsApp ativos

- `558894227586:33@s.whatsapp.net`
- `558894227586:34@s.whatsapp.net`

Ambos com:
- `platform`: smba
- `business_name`: aci
- `push_name`: aci

## Problemas conhecidos

### 1. Duas instâncias conectadas ao mesmo número

Existem **duas instâncias conectadas para o mesmo número** `558894227586` (`minha-instancia` e `aci`). Isso causa:
- Eventos duplicados
- Notificações duplicadas
- Processamento duplicado

**Recomendação**: Escolher qual instância manter e fazer logout/remoção da duplicada.

### 2. Serviços principal e web fora do ar

Os serviços `whatsmiau2_whatsmiau2` e `whatsmiau2_web` estão com 0/1 réplicas. Apenas o Redis está funcionando.

### 3. Ausência de autenticação nos endpoints da API

A API `api-iau2` **não possui middleware de autenticação** nos seus próprios endpoints. O `API_KEY` configurado é usado apenas para chamadas ao backend legado. Todos os endpoints próprios estão abertos.

### 4. Settings persistidos em JSON, não no SQLite

As configurações do sistema são salvas em `artifacts/settings.json` (arquivo JSON), não nas tabelas do banco SQLite.

### 5. Endpoints de teste são stubs

Os endpoints `TestGolang`, `TestEvolution`, `TestMercadoPago`, `TestOpenAI` retornam sucesso hardcoded. Apenas `TestAgent` simula uma resposta real.

## Repositórios

| Repositório | URL |
|-------------|-----|
| GitHub | `https://github.com/automacoescomerciaisintegradas/whatsmiau2.git` |
| Git local (VPS) | `/home/git/repos/cleudocode.git` |

## Variáveis de ambiente (produção)

| Variável | Valor |
|----------|-------|
| `GO_PORT` | 8085 |
| `PUBLIC_URL` | `https://api.automacoescomerciais.com.br` |
| `DB_URL` | `file:/app/data/data.db?_foreign_keys=on` |
| `DIALECT_DB` | sqlite3 |
| `DEFAULT_INSTANCE` | minha-instancia |
| `CACHE_REDIS_ENABLED` | true |
| `REDIS_URL` | redis:6379 |
| `WEB_PUBLIC_URL` | `https://iau2.com.br` |

## Próximos passos recomendados

1. **Restaurar os serviços** `whatsmiau2_whatsmiau2` e `whatsmiau2_web` (ambos com 0/1 réplicas)
2. **Remover instância duplicada** — manter `minha-instancia` ou `aci`, não ambas
3. **Implementar autenticação** nos endpoints próprios da API
4. **Migrar settings** de JSON para SQLite
5. **Implementar handlers reais** para os endpoints de teste (TestGolang, TestEvolution, etc.)
6. **Migrar frontend** de `public/` para `web/` (consolidar)
