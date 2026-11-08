AGENTS.md dosyasını oku ve bu repo için sadece başlangıç iskeletini kur. Oyun mantığı yazma.
Ortam: Windows, PowerShell, Go 1.26, Node 24, Docker Desktop (WSL2).

1. Kök dosyalar
   - .gitignore (Go, Node/Expo, .env, IDE dosyaları)
   - .env.example: DATABASE_URL=postgres://songguess:songguess@localhost:5432/songguess?sslmode=disable, PORT=8080
   - docker-compose.yml: postgres:17, kullanıcı/şifre/db "songguess", 5432 portu, named volume, healthcheck
   - README.md: projeyi lokalde çalıştırma adımları

2. Go API (api/)
   - `go mod init github.com/BartuCelik/song-guess/api`
   - AGENTS.md'deki klasör yapısını oluştur (cmd/api, internal/config, internal/httpapi, internal/game, internal/store, internal/source, internal/jobs, db/migrations, db/queries). Boş paketlere sadece doc.go koy.
   - internal/config: DATABASE_URL ve PORT'u env'den oku.
   - cmd/api/main.go: config yükle, pgxpool ile Postgres'e bağlan, slog JSON logger, net/http ServeMux.
   - GET /health → {"status":"ok","db":"ok"} (DB'ye ping atarak). DB yoksa 503 dönsün.
   - SIGINT ile graceful shutdown.
   - internal/httpapi için /health handler'ının bir unit testi.
   - İlk goose migration: db/migrations/00001_init.sql, sadece `CREATE EXTENSION IF NOT EXISTS pg_trgm;` içersin. Tabloları henüz oluşturma.

3. Mobil (apps/mobile)
   - Elle dosya yazma: `npx create-expo-app@latest apps/mobile --template default` komutunu çalıştır.
   - Varsayılan şablondaki örnek ekranları sadeleştir: tek bir ana ekran, "song-guess" başlığı ve API'nin /health sonucunu gösteren bir metin.
   - API adresi için EXPO_PUBLIC_API_URL env değişkeni kullan; apps/mobile/.env.example oluştur. Telefonda localhost çalışmayacağı için README'ye bilgisayarın yerel IP'sini yazmayı not et.
   - NativeWind ve TanStack Query'yi henüz kurma, bir sonraki adımda kuracağız.

4. Bitirince
   - Oluşturduğun dosyaların ağacını göster.
   - Benim çalıştırmam gereken doğrulama komutlarını sırayla yaz: docker compose up -d, go test ./..., go run ./cmd/api, curl /health, npx expo start.
   - Commit atma, ben kontrol edip atacağım.