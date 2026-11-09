# song-guess

A mobile song-guessing game built around **themed playlists**: pick a list like *Turkish Pop Mix* or
*Rock Mix* and see how fast you can recognize its songs, alone or with friends.

> **Status: early development.** The project skeleton is in place (Go API, Expo app, local Postgres).
> Game logic is not implemented yet.

## Game modes

### Solo guessing
Pick a playlist and play through it song by song.

- You hear the first second of a song.
- Guess it from the search box, or skip.
- Every wrong guess or skip makes the clip longer (1 → 2 → 4 → 7 → 11 → 16 s).
- You get six tries per song.

### Song Quiz (party mode)
Played together on **one phone**.

- Pick a playlist and add the players.
- A clip of the song plays. The first version uses 30-second Deezer previews, so the clip is usually from the middle of the song. Playing from the very start is planned via Spotify.
- The first person to call out the **title and artist** wins the round. Tap their name to give them the point.
- The scoreboard tracks the game until the last round.

## Tech stack

| Layer | Tech |
|---|---|
| Mobile | [Expo](https://expo.dev) (React Native, expo-router, TypeScript) |
| API | Go: `net/http`, `pgx`, `slog` |
| Database | PostgreSQL 17, [goose](https://github.com/pressly/goose) migrations |
| Music data | [Deezer API](https://developers.deezer.com/api) (planned) |

## Repository layout

```
api/                  Go API
  cmd/api/            entry point
  internal/           config, HTTP handlers, game, store, source, jobs
  db/migrations/      goose migrations
apps/mobile/          Expo app
docker-compose.yml    local Postgres
PROJECT.md            project status, scope and decisions (kept up to date)
```

## Getting started

### Requirements

- Go 1.26
- Node 24
- Docker Desktop (on Windows, with WSL2)

The commands below are for PowerShell.

### 1. Start Postgres

```powershell
docker compose up -d
docker compose ps   # wait until postgres is "healthy"
```

### 2. Run the API

The API reads its config from environment variables. It does not load `.env` files.

```powershell
cd api
$env:DATABASE_URL = "postgres://songguess:songguess@localhost:5433/songguess?sslmode=disable"
$env:PORT = "8080"
go test ./...
go run ./cmd/api
```

Check it from another terminal:

```powershell
curl.exe http://localhost:8080/health
# 200 {"db":"ok","status":"ok"}
# 503 {"db":"down","status":"degraded"} if Postgres is unreachable
```

Apply the migrations:

```powershell
go run github.com/pressly/goose/v3/cmd/goose@latest -dir api/db/migrations postgres $env:DATABASE_URL up
```

### 3. Run the mobile app

```powershell
cd apps/mobile
Copy-Item .env.example .env
npm install
npx expo start
```

**On a physical phone, `localhost` will not work** because it points to the phone itself. Set your
computer's local IP in `apps/mobile/.env` instead:

```powershell
ipconfig   # look for the "IPv4 Address" of your Wi-Fi/Ethernet adapter, e.g. 192.168.1.23
```

```
EXPO_PUBLIC_API_URL=http://192.168.1.23:8080
```

For this to work:

- The phone and the computer must be on the same network.
- Windows Firewall must allow inbound connections on port 8080. Windows usually asks the first time `go run` starts listening.
- Restart `npx expo start` after changing `.env`.

## Roadmap

- [x] Project skeleton: API health check, Expo app, local Postgres
- [x] Mobile UI foundation (NativeWind, TanStack Query)
- [ ] Database schema for songs and playlists
- [ ] Deezer playlist import
- [ ] Solo guessing mode
- [ ] Song Quiz (party mode) on a single phone
- [ ] Later: daily mode, user-created playlists, multi-phone rooms over WebSocket

For the detailed status and the decisions behind it, see [PROJECT.md](PROJECT.md).
