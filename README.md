# song-guess

A mobile song-guessing game built around **themed playlists**: pick a list like *Turkish Pop Mix* or
*Rock Mix* and see how fast you can recognize its songs, alone or with friends.

> **Status: early development.** Solo guessing is playable end to end (API + mobile screens).
> Song Quiz (party mode) is not built yet.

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
| Music data | [Deezer API](https://developers.deezer.com/api) (public, no API key) |

## Repository layout

```
api/                  Go API
  cmd/api/            entry point
  cmd/migrate/        applies migrations
  cmd/import/         imports a Deezer playlist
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

The API reads `DATABASE_URL` and `PORT` from the environment. If they are not set, it loads them from
`api/.env` or the repo root `.env`. Variables already set in the shell take precedence.

```powershell
Copy-Item .env.example .env   # once, in the repo root
cd api
go run ./cmd/migrate          # apply database migrations
go run ./cmd/import -deezer 1249073201 -slug turkce-pop -name "Türkçe Pop Karışık"
go run ./cmd/api
```

`cmd/import` copies a Deezer playlist (the id is in `deezer.com/playlist/<id>`). Running it again with
the same `-slug` replaces that playlist's songs. Tracks that Deezer marks as unplayable are skipped.

Check it from another terminal:

```powershell
curl.exe http://localhost:8080/health
# 200 {"db":"ok","status":"ok"}
# 503 {"db":"down","status":"degraded"} if Postgres is unreachable
```

Other endpoints:

| Endpoint | Returns |
|---|---|
| `GET /playlists` | all playlists with their song counts |
| `GET /songs/search?q=tarkan&playlist=turkce-pop` | up to 10 matches. Case, typos and Turkish letters are ignored (`simarik` finds *Şımarık*). Without `playlist` it searches every song |
| `GET /songs/{id}/preview` | a fresh 30 s Deezer preview URL. These URLs expire within hours, so the API never stores them |
| `POST /rounds` `{"playlist":"turkce-pop"}` | starts a solo round with a random song from the list: `{roundId, previewUrl, clipSec, attemptsLeft}`. The song itself stays hidden |
| `POST /rounds/{id}/guess` `{"songId":5}` or `{"skip":true}` | `{correct, finished, clipSec, attemptsLeft}`, plus `song` once the round is over (solved or six misses). `409` if the round is already finished |

Try a round from PowerShell:

```powershell
$r = Invoke-RestMethod -Method Post http://localhost:8080/rounds -ContentType application/json -Body '{"playlist":"turkce-pop"}'
Invoke-RestMethod -Method Post "http://localhost:8080/rounds/$($r.roundId)/guess" -ContentType application/json -Body '{"skip":true}'
```

### Tests

```powershell
cd api
go test ./...
```

The store tests need a separate, throwaway database and are skipped without one:

```powershell
docker compose exec postgres psql -U songguess -c "CREATE DATABASE songguess_test"   # once
$env:TEST_DATABASE_URL = "postgres://songguess:songguess@localhost:5433/songguess_test?sslmode=disable"
go test ./...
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
- [x] Database schema for songs and playlists
- [x] Deezer playlist import, playlist list and song search endpoints
- [x] Solo guessing mode: API (rounds, guesses, clip lengths)
- [x] Solo guessing mode: mobile screens (playlist picker, clip player, guess search, reveal, on-device streaks)
- [ ] Song Quiz (party mode) on a single phone
- [ ] Later: daily mode, user-created playlists, multi-phone rooms over WebSocket

For the detailed status and the decisions behind it, see [PROJECT.md](PROJECT.md).
