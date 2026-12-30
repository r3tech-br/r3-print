# Arquitetura — R3 Print

## Visão

Site institucional estático com **PHP pontual** (formulários, proxies, onboarding).
Sem framework MVC: cada página HTML ou `*.php` na raiz de `public/`.

```text
Navegador
  → Nginx (TLS, r3tech.app.br)
  → PHP-FPM (host :18000)
  → public/*.php | public/*.html
  → (contratar) public/contratar/api/*.php → HTTPS → Gestão /api/onboarding
```

## Pastas principais

| Caminho | Função |
| --- | --- |
| `public/` | Document root; páginas, assets, `composer.json` |
| `public/contratar/` | Fluxo de contratação (HTML + `api/proxy.php`, bridges CNPJ/módulos) |
| `public/components/` | Fragmentos HTML reutilizáveis |
| `public/js/` | Scripts do site; PHPMailer embutido |
| `tools/deploy/` | `vps-deploy.sh`, `bootstrap-vps.sh` |
| `docs/agents/` | Harness para agentes |

## Configuração

- `public/.env` — URLs do ERP, token de onboarding, LGPD (somente servidor).
- `public/contratar/api/env.*.example` — variantes documentadas do proxy.

## Deploy

Checkout Git em `/opt/r3-print`. Nginx `root` aponta para `public/`. Script
`tools/deploy/vps-deploy.sh` faz `git pull` e `composer install` em `public/`.

## Métricas

- Coleta: `public/js/r3-metrics.js` (via `menu.js` nas páginas principais).
- API: `POST /api/analytics/collect.php`, consulta pública `GET /api/analytics/query.php`.
- Persistência: `data/analytics/metrics.sqlite` (gitignored). Doc: [docs/dev/analytics/README.md](../../dev/analytics/README.md).

## O que não fica neste repo

- Banco de dados operacional (preços no site podem usar API ou estáticos).
- Regras fiscais, usuários ERP, migrations CI4.
- Orquestração Docker do site (runtime é PHP-FPM no host da VPS).