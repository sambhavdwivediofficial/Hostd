# HOSTD — Production Deployment Guide

This is the real, end-to-end path from "code on my laptop" to "live platform anyone can deploy to", using this repo as-is.

## 1. Get a control-plane server

Any VPS works (Hetzner, DigitalOcean, etc). Minimum: 2 GB RAM, Ubuntu 22.04+, Docker installed.

```bash
curl -fsSL https://get.docker.com | sh
git clone https://github.com/sambhavdwivediofficial/Hostd.git /opt/hostd
cd /opt/hostd
cp .env.example .env
```

Edit `/opt/hostd/.env`:
- Set real random values for `JWT_SECRET`, all `POSTGRES_PASSWORD`/`REDIS_PASSWORD`
- `APPS_DOMAIN=yourdomain.in`
- `DASHBOARD_URL=https://app.yourdomain.in`
- `CADDY_ACME_EMAIL=you@yourdomain.in`

## 2. Point DNS

At your domain registrar, add:
- `A` record: `app.yourdomain.in` → this server's public IP
- `A` record: `api.yourdomain.in` → same IP
- `A` record: `*.yourdomain.in` (wildcard, for auto-generated app subdomains) → same IP

## 3. Update the Caddyfile for your real domains

Edit `infra/caddy/Caddyfile`, replace the two static blocks with your real hostnames:
```
app.yourdomain.in {
	reverse_proxy dashboard:3000
}

api.yourdomain.in {
	reverse_proxy control-plane:8080
}

import /etc/caddy/sites/*.caddy
```

## 4. Start the whole stack

```bash
docker-compose up -d --build
```
This starts postgres, redis, control-plane, dashboard, and Caddy. Caddy automatically gets a free HTTPS certificate for both domains.

## 5. Connect worker servers

For every VPS you want to deploy apps onto, run the command the dashboard gives you when you click "Add server" — it installs the agent as a systemd service, so it survives reboots and restarts automatically on crash.

## 6. GitHub auto-deploy (optional)

In your GitHub repo → Settings → Webhooks → Add webhook:
- Payload URL: `https://api.yourdomain.in/api/v1/webhooks/github`
- Content type: `application/json`
- Secret: same value as `GITHUB_WEBHOOK_SECRET` in your `.env`

Now every `git push` to a repo you've already deployed will auto-rebuild and redeploy it.

## 7. CI/CD (optional, for HOSTD's own code)

If you want GitHub Actions to auto-build and redeploy HOSTD itself when you push changes to this repo: remove `.github/` from `.gitignore`, commit the workflow files, and add these repo secrets: `DEPLOY_HOST`, `DEPLOY_USER`, `DEPLOY_SSH_KEY`.

## Not yet production-hardened

Be honest with yourself before opening this to the public internet:
- No rate limiting on auth endpoints
- No GitHub OAuth (email/password only)
- File upload and managed-database provisioning are stubs
- No automated test suite yet

Fine for personal use or a small trusted team. Needs more work before onboarding strangers.
