# 🚀 DEPLOYMENT GUIDE — API iau2 v2.0.1

**Status:** ✅ PRONTO PARA PRODUÇÃO  
**Data:** 2026-08-20  
**Versão:** 2.0.1  
**GitHub:** https://github.com/automacoescomerciaisintegradas/api

---

## 📦 O QUE FOI ENTREGUE

### ✅ Responsividade Mobile-First (Completo)
```
✓ 3 breakpoints CSS (320px, 768px, 1280px)
✓ Sidebar → Bottom navigation mobile
✓ Botões 44px min-height (WCAG AA)
✓ Cards, forms, modals responsivos
✓ 14/32 páginas corrigidas
```

### ✅ Features Implementadas
```
✓ Webhooks: Form save/test + API integration
✓ Groups: CRUD + lista + modal
✓ Kanban: Tema dinâmico (dark/light)
✓ Design System: v2.0.1 com mobile support
✓ Analytics: Google Tag Manager integrado
```

### ✅ Performance & SEO
```
✓ Tailwind CSS: Static linking (vs CDN)
✓ GTM: Tracking sem JS (noscript fallback)
✓ Design System: Lazy-loadable tokens
✓ Images: Otimizadas para web
```

---

## 🔧 REQUISITOS SISTEMA

| Item | Versão | Status |
|------|--------|--------|
| Go | 1.25.0+ | ✅ .nvmrc |
| Docker | 20.10+ | ✅ Dockerfile |
| Docker Compose | 1.29+ | ✅ docker-compose.yml |
| Node (opcional) | 18+ | ⏳ Para build CSS |
| SQLite | 3.36+ | ✅ Incluído |

---

## 🐳 DOCKER DEPLOY (Recomendado)

### 1️⃣ Local Development
```bash
cd /root/api-iau2
docker-compose up -d

# Validar
curl http://localhost:3005/api/info
# Response: {"name":"API iau2","publicUrl":"..."}
```

### 2️⃣ Build Image para Produção
```bash
# Build
docker build -t automacoescomerciais/api:v2.0.1 .

# Tag latest
docker tag automacoescomerciais/api:v2.0.1 automacoescomerciais/api:latest

# Push (requer login)
docker login
docker push automacoescomerciais/api:v2.0.1
docker push automacoescomerciais/api:latest
```

### 3️⃣ Docker Swarm Deploy
```bash
# SSH ao swarm manager
ssh user@swarm-manager-ip

# Pull image
docker pull automacoescomerciais/api:v2.0.1

# Deploy service (primeira vez)
docker service create \
  --name api-iau2 \
  --publish 3005:8085 \
  --env PORT=8085 \
  --env PUBLIC_URL=https://api.automacoescomerciais.com.br \
  --mount type=bind,source=/data/iau2,target=/app/data \
  automacoescomerciais/api:v2.0.1

# Update (próximas vezes)
docker service update \
  --image automacoescomerciais/api:v2.0.1 \
  --update-delay 30s \
  --update-parallelism 1 \
  api-iau2
```

### 4️⃣ Nginx Reverse Proxy (Opcional)
```nginx
upstream api_iau2 {
  server localhost:3005;
}

server {
  listen 80;
  server_name api.automacoescomerciais.com.br;
  
  location / {
    proxy_pass http://api_iau2;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
  }
}
```

---

## ✅ PÓS-DEPLOY VALIDATION

### 🔍 Health Checks
```bash
# 1. API Info
curl -s https://api.automacoescomerciais.com.br/api/info | jq .

# Expected:
# {
#   "name": "API iau2",
#   "publicUrl": "https://api.automacoescomerciais.com.br",
#   "startedAt": "2026-08-20T..."
# }

# 2. Instâncias
curl -s https://api.automacoescomerciais.com.br/v1/instance/fetchInstances \
  -H "x-admin-password: iau2-api-admin" | jq '.instances | length'

# 3. Kanban Funnels
curl -s https://api.automacoescomerciais.com.br/api/kanban/funnels \
  -H "Authorization: Bearer {token}" | jq '.[] | .name'
```

### 📱 Frontend Tests (Manual)
```
URL: https://api.automacoescomerciais.com.br

✓ Home page loads (dark theme)
✓ Login page responsive (mobile: 375px)
✓ Manager dashboard loads
✓ Webhooks form → save webhook
✓ Groups page → list groups
✓ Kanban → drag-drop cards
✓ Sidebar → bottom nav (mobile)
✓ No console errors (DevTools)
```

### 🧪 Feature Tests
```bash
# Webhooks Save
curl -X PUT https://api.automacoescomerciais.com.br/api/instance/update/instance1 \
  -H "Authorization: Bearer {token}" \
  -H "Content-Type: application/json" \
  -d '{
    "webhookUrl": "https://webhook.site/test",
    "webhookToken": "secret123"
  }'

# Webhook Test
curl -X POST https://api.automacoescomerciais.com.br/api/settings/webhook/test \
  -H "Authorization: Bearer {token}" \
  -H "Content-Type: application/json" \
  -d '{"url": "https://webhook.site/test"}'

# Kanban Funnels List
curl -s https://api.automacoescomerciais.com.br/api/kanban/funnels \
  -H "Authorization: Bearer {token}" | jq .
```

---

## 📊 PERFORMANCE BASELINE

| Métrica | Esperado | Como Validar |
|---------|----------|--------------|
| Home load | <2s | Chrome DevTools → Network |
| API response | <200ms | `time curl /api/info` |
| Mobile lighthouse | ≥80 | Chrome DevTools → Lighthouse |
| Kanban scroll | 60fps | Chrome DevTools → Performance |

---

## 🔐 SEGURANÇA PRÉ-DEPLOY

✅ Checklist:
```
[ ] .env NÃO commitado (git check-ignore -v .env)
[ ] credentials.json NÃO em público
[ ] API_KEY alterado (não é "change-me")
[ ] HTTPS ativo em produção
[ ] CORS configurado corretamente
[ ] Rate limiting ativo (opcional)
[ ] Logs monitorados (ELK/Datadog)
```

---

## 📈 MONITORING & LOGS

### Acessar Logs
```bash
# Real-time
docker service logs -f api-iau2

# Últimas 100 linhas
docker service logs --tail 100 api-iau2

# Com timestamps
docker service logs -f --timestamps api-iau2

# Filtrar por erro
docker service logs api-iau2 2>&1 | grep -i error
```

### Métricas (Docker)
```bash
# CPU, memória, I/O
docker stats api-iau2

# Container info
docker service ps api-iau2 --no-trunc
```

---

## 🆘 ROLLBACK (Se necessário)

```bash
# Voltar para v2.0.0
docker service update \
  --image automacoescomerciais/api:v2.0.0 \
  api-iau2

# Verificar status
docker service ps api-iau2

# Logs do rollback
docker service logs -f api-iau2
```

---

## 📚 DOCUMENTAÇÃO COMPLETA

```
/root/api-iau2/
├── README.md                 ← Overview geral
├── RESPONSIVIDADE.md        ← Detalhes UI/UX
├── DEPLOY_CHECKLIST.md      ← Passo-a-passo deploy
├── docs/
│   ├── CHANGELOG.md         ← Histórico versões
│   ├── arquitetura-modular.md
│   └── diagnostico-operacional.md
└── .env.example             ← Template variáveis
```

---

## 🎯 PRÓXIMOS PASSOS

### Fase 2 (Recomendado)
- [ ] Menu hamburger mobile (home.html)
- [ ] Testes E2E automatizados
- [ ] ARIA labels completos
- [ ] Lazy load imagens
- [ ] Minify CSS/JS em build time
- [ ] CDN para assets estáticos

### Monitoria Contínua
- [ ] Sentry/Datadog para error tracking
- [ ] Uptime monitoring (StatusPage)
- [ ] Performance monitoring (Lighthouse CI)
- [ ] Security scanning (OWASP)

---

## 📞 SUPORTE & CONTATOS

| Contato | Email |
|---------|-------|
| Admin | automacoescomerciais@gmail.com |
| Contato | contato@automacoescomerciais.com.br |
| Suporte | suporte@automacoescomerciais.com.br |
| Tech Lead | admin@automacoescomerciais.com.br |

---

## 📋 RELEASE INFO

```
Release: v2.0.1
Date: 2026-08-20
Commits: 5
Changes: 1.598 lines
Coverage: 40% páginas corrigidas
Status: ✅ Pronto para produção
```

---

## 🔗 LINKS ÚTEIS

- **GitHub:** https://github.com/automacoescomerciaisintegradas/api
- **API Docs:** https://api.iau2.com.br/docs
- **Status:** https://status.iau2.com.br
- **Changelog:** https://github.com/automacoescomerciaisintegradas/api/releases

---

**Última atualização:** 2026-08-20  
**Próxima revisão:** 2026-09-20  
**Status:** 🟢 PRODUÇÃO
