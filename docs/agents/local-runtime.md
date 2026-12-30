# Runtime local (R3 Print)

## Servidor embutido PHP

```bash
cd /run/media/luan/Trabalho/r3-print
cp public/.env.example public/.env.local   # opcional; não versionar
php -S 127.0.0.1:8765 -t public
```

| URL | Uso |
| --- | --- |
| `http://127.0.0.1:8765/` | Home (`index.php`) |
| `http://127.0.0.1:8765/contratar/contratar.html` | Fluxo contratar |

Para testar onboarding de ponta a ponta, preencher `.env` com URLs/tokens de um
ambiente Gestão **de homologação** — nunca transmitir nota fiscal; respeitar
`AGENTS.md` do Gestão.

## Composer (Mercado Pago)

```bash
cd public && composer install --no-dev
```

## Lint

```bash
rg --files public | rg '\.php$' | xargs -r php -l
```

## Proibições

- Não versionar `public/.env` com tokens reais.
- VPS e `https://r3tech.app.br` em escrita: confirmação explícita (`vps-access-confirmation.mdc`).
- Publicar código em PROD só via Git + `vps-deploy.sh` (`deploy-via-git-only.mdc`).