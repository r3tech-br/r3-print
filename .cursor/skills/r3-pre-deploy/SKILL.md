---
name: r3-pre-deploy
description: Use before push to main / deploy VPS — php -l public, optional composer validate in public/.
---

# r3-pre-deploy

Checklist leve antes de `git push` na `main`:

```bash
cd public
composer validate --no-check-publish 2>/dev/null || true
rg --files . | rg '\.php$' | xargs -r php -l
```

Deploy PROD: push → `/opt/r3-print/tools/deploy/vps-deploy.sh main` (ou workflow com secrets).

Não há PHPUnit neste repo por padrão.