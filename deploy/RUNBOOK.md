# Deploy IonDomo — Oracle Always Free + HTTPS (case #12)
1. OCI Console: criar VM Always Free (ARM Ampere A1, Ubuntu 22.04). Abrir portas 80/443 na Security List + no firewall da VM.
2. Apontar DNS: registro A `api.SEU_DOMINIO` -> IP publico da VM.
3. SSH na VM; instalar Docker + compose plugin.
4. Clonar repo; `cd deploy`.
5. Criar `.env` com POSTGRES_PASSWORD, JWT_SECRET, CORS_ORIGINS (inclua a origem Vercel), API_DOMAIN=api.SEU_DOMINIO.
6. `docker compose up -d --build`. Caddy emite TLS automaticamente.
7. Aplicar migrations no db do compose.
8. Vercel: setar NEXT_PUBLIC_API_URL=https://api.SEU_DOMINIO e redeploy.
9. Smoke: curl https://api.SEU_DOMINIO/api/v1/auth/login (POST) e dashboard com JWT.
