# Changelog — API iau2

## [2.0.0] — 2026-07-18

### Adicionado
- Módulo completo de Settings/AI com 17 endpoints para configuração de OpenAI, MercadoPago, Evolution, N8N, Company, Call Agent, Webhook, e AI Agent
- Módulo de mensageria com proxy para envio de texto, áudio e mídia via WhatsApp
- Módulo de grupos para listagem de grupos WhatsApp
- Módulo de proxy catch-all para compatibilidade com rotas legadas (/v1/* e /api/*)
- Suporte a SIP (configuração e consulta) por instância
- Suporte a Webhook por instância (consulta e configuração)
- Atualização de instâncias via PUT /api/instance/update/:name
- Rota /api/iau2-api/channels/resolve-links para resolução de links de canais
- Redis 7 para cache (serviço whatsmiau2_redis)
- 16 tabelas SQLite (instances, users, plans, subscriptions, tickets, payments, automation_rules, automation_actions, automation_executions, leads, enterprise_leads, free_trial_usages, hourly_stats, daily_stats, session_metrics, instance_stats)
- Frontend novo em web/ com 32 páginas (home, dashboard, manager, CRM, docs, instancias, settings, kanban, webhooks, channels, groups, disparador, etc.)
- Documentação atualizada (README.md, rotas-recuperadas.md, arquitetura-modular.md)

### Alterado
- Rotas de instância agora disponíveis tanto em /v1/instance/* quanto /api/instance/* para compatibilidade
- Nome do app atualizado de "whatsmiau2" para "API iau2"
- URL pública consolidada como https://api.iau2.com.br
- Frontend legado movido de public-legacy/ para public/
- Documentação de rotas completamente reescrita para refletir o estado atual do código

### Removido
- Referências a rotas inexistentes como /api/whatsmiau2/send-text e /api/whatsmiau2/send-media
- Documentação desatualizada sobre rotas que não existiam no backend

### Corrigido
- Inconsistência entre documentação e rotas reais do backend
- Referências a URLs localhost:3002 na documentação (agora usa URL relativa ou PUBLIC_URL)

## [1.0.0] — 2026-06-10

### Adicionado
- Reimplementação inicial da API a partir do serviço legado iau2-api
- Módulo de instâncias (listagem, criação, conexão, logout, remoção)
- Frontend legado recuperado (public-legacy/)
- Snapshots do banco extraídos (artifacts/data.db, artifacts/sessions.db)
- Diagnóstico operacional e mapeamento de rotas
- Home nova e página de arquitetura modular
- Compatibilidade com backend legado via proxy
- Configuração via variáveis de ambiente
- Deploy via systemd ou Docker Swarm
