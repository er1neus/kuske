# KuSke: Docker microservices layout

## Services

- `frontend` serves files from `static` with nginx and proxies `/api/*` to `api`.
- `api` runs the Gin application, owns Postgres access, auth, tasks, Telegram linking, scheduling, and SSE events.
- `bot` runs the Telegram bot as a separate process. It talks to `api` through protected internal endpoints and does not connect to Postgres directly.
- `postgres` stores application data.
- `migrate` applies SQL migrations before the API starts.

## Request flow

```text
Browser -> frontend/nginx -> api -> postgres
Telegram -> bot -> api -> postgres
```

The bot uses `INTERNAL_API_TOKEN` in the `X-Internal-Token` header for internal routes. This keeps the database owned by the API service and preserves realtime SSE updates, because task changes still pass through the API broadcaster.

## Run

Create `.env` from `.env.example`, fill `JWT_SECRET`, `TELEGRAM_TOKEN`, `BOT_USERNAME`, and `INTERNAL_API_TOKEN`, then run:

```bash
docker compose up -d --build
```

Open:

```text
http://localhost:8090
```

Useful checks:

```bash
docker compose ps
docker compose logs --tail=80 api
docker compose logs --tail=80 bot
```

The old monolithic local entrypoint still exists:

```bash
go run ./cmd/server/main.go
```
