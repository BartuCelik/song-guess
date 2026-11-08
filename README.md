# song-guess

Monorepo:

- `api/` — Go API (net/http, pgxpool, slog)
- `apps/mobile/` — Expo (React Native) app
- `docker-compose.yml` — local Postgres 17

## Requirements

Go 1.26, Node 24, Docker Desktop (WSL2).

## Run locally (PowerShell)

### 1. Postgres

```powershell
docker compose up -d
docker compose ps   # wait until postgres is "healthy"
```

### 2. API

The API reads config from environment variables (it does not load `.env` files itself).

```powershell
cd api
$env:DATABASE_URL = "postgres://songguess:songguess@localhost:5432/songguess?sslmode=disable"
$env:PORT = "8080"
go test ./...
go run ./cmd/api
```

Check it (in another terminal):

```powershell
curl.exe http://localhost:8080/health
# 200 {"db":"ok","status":"ok"}  — or 503 {"db":"down","status":"degraded"} if Postgres is unreachable
```

Migrations live in `api/db/migrations` (goose format). To apply them:

```powershell
go run github.com/pressly/goose/v3/cmd/goose@latest -dir api/db/migrations postgres $env:DATABASE_URL up
```

### 3. Mobile

```powershell
cd apps/mobile
Copy-Item .env.example .env
npm install
npx expo start
```

**On a physical phone `localhost` will not work** — it points to the phone itself. Put your computer's
local IP in `apps/mobile/.env`:

```powershell
ipconfig   # look for "IPv4 Address" of your Wi-Fi/Ethernet adapter, e.g. 192.168.1.23
```

```
EXPO_PUBLIC_API_URL=http://192.168.1.23:8080
```

Phone and computer must be on the same network, and Windows Firewall must allow inbound connections on
port 8080 (Windows usually asks the first time `go run` starts listening). Restart `npx expo start` after
changing `.env`.
