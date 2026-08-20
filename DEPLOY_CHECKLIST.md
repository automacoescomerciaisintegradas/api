# Deploy Checklist — API iau2 v2.0.1

## 📋 Pré-Deploy

### ✅ Verificações Git
- [x] Todos os commits fizeram push para `origin/main`
- [x] Sem mudanças locais (`git status clean`)
- [x] .gitignore validado (sem .env, credentials)
- [x] SSH key configurada para GitHub

### ✅ Build & Assets
- [x] `design-system.css` atualizado (mobile tokens)
- [x] `tailwind.min.css` linkado estaticamente
- [x] `public/assets/` com todas as dependências
- [x] `web/` com 14 páginas corrigidas

### ✅ Backend Validation
- [x] Go binário compilado (`api-iau2` or `api-iau2.exe`)
- [x] SQLite database schema OK (Kanban tables)
- [x] Environment variables template (`.env.example`)
- [x] Docker image buildable

### ✅ API Endpoints Testados
- [x] `GET /api/info` → info response
- [x] `GET /v1/instance/fetchInstances` → instâncias
- [x] `POST /api/kanban/funnels` → funnels CRUD
- [x] `PUT /api/instance/update/{name}` → webhooks save
- [x] `POST /api/settings/webhook/test` → webhook test

---

## 🚀 Deploy Steps

### Local (Development)
```bash
cd /root/api-iau2
docker-compose up -d
sleep 5
curl http://localhost:3005/api/info
```

### Staging (Recomendado antes de Prod)
```bash
# 1. Build image
docker build -t automacoescomerciais/api:v2.0.1 .

# 2. Push para registry
docker push automacoescomerciais/api:v2.0.1

# 3. Deploy Swarm
docker service update --image automacoescomerciais/api:v2.0.1 api-iau2
```

### Production (Docker Swarm)
```bash
# 1. SSH ao manager node
ssh user@production-swarm-manager

# 2. Pull latest
docker pull automacoescomerciais/api:v2.0.1

# 3. Update service
docker service update \
  --image automacoescomerciais/api:v2.0.1 \
  --update-delay 30s \
  --update-parallelism 1 \
  api-iau2

# 4. Monitor rollout
docker service ps api-iau2 --no-trunc
docker logs $(docker ps -q -f label=com.docker.swarm.service.name=api-iau2)
```

---

## ✅ Post-Deploy Validation

### Health Checks
```bash
# API Info
curl -s https://api.automacoescomerciais.com.br/api/info | jq .

# Kanban API
curl -s https://api.automacoescomerciais.com.br/api/kanban/funnels \
  -H "Authorization: Bearer {token}" | jq .

# Webhook Config
curl -s https://api.automacoescomerciais.com.br/api/instance/webhook/{instanceName} \
  -H "Authorization: Bearer {token}" | jq .

# Health (optional endpoint)
curl -s https://api.automacoescomerciais.com.br/health || echo "Not implemented"
```

### Frontend Tests (Manual)
- [ ] Home: Dark theme gradients visible
- [ ] Manager: Sidebar mobile → bottom nav (<768px)
- [ ] Webhooks: Form save/test working
- [ ] Groups: List + create modal responsive
- [ ] Kanban: Cards drag-drop, theme toggle
- [ ] Auth: Login/register mobile friendly

### Browser DevTools (Per Page)
- [ ] Chrome: Lighthouse score ≥80
- [ ] Firefox: No console errors
- [ ] Safari: Backdrop filter renders
- [ ] Responsiveness: No horizontal scroll

---

## 🔍 Monitoring Pós-Deploy

### Logs
```bash
# Real-time logs
docker service logs -f api-iau2

# Last 100 lines
docker service logs --tail 100 api-iau2

# With timestamps
docker service logs -f --timestamps api-iau2
```

### Metrics (if available)
- CPU usage: `docker stats api-iau2`
- Memory: Monitor container memory
- Requests: Check API request rate

### Alerts
- [ ] Configure Slack/Discord alerts for errors
- [ ] Monitor 5xx response codes
- [ ] Alert on database size growth
- [ ] Check webhook deliveries

---

## 🆘 Rollback Plan

### Se algo der errado
```bash
# Rollback para versão anterior
docker service update \
  --image automacoescomerciais/api:v2.0.0 \
  api-iau2

# Verificar status
docker service ps api-iau2

# Ver logs do rollback
docker service logs -f api-iau2
```

---

## 📊 Release Info

| Campo | Valor |
|-------|-------|
| Versão | 2.0.1 |
| Data | 2026-08-20 |
| Commits | 4 principais |
| Mudanças | 1.342 linhas |
| Páginas corrigidas | 14/32 |
| Features novas | Webhooks form, Groups CRUD, Kanban tema |
| Performance | GTM +Analytics, Tailwind static |

---

## 📞 Contato & Suporte

- **Admin Emails:** automacoescomerciais@gmail.com, contato@automacoescomerciais.com.br
- **GitHub Issues:** https://github.com/automacoescomerciaisintegradas/api/issues
- **Documentação:** /root/api-iau2/RESPONSIVIDADE.md

---

**Status:** ✅ Pronto para deploy em produção
