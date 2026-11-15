# song-guess — Proje Durumu

> İkimizin çalışma notu. **Her commit'ten sonra güncellenir.**
> Kurulum ve çalıştırma adımları için: [README.md](README.md).

**Son güncelleme:** 2026-11-15 · **Son commit:** `feat/mode1-screens` (PR açıldı, merge bekliyor) · **Açık iş:** gerçek listeler

---

## Kaldığımız yer (2026-11-15)

**Bu oturumda yapılanlar:**
- Mod 1 iPhone'da denendi, hepsi çalışıyor: klip süreleri, sessiz modda ses, tahmin/geç/sonuç akışı, uygulamayı kapatıp açınca skor/seri duruyor. Telefondan API'ye erişim de tamam.
- Düzeltme: oyun ekranında seri satırı iOS'un başlık çubuğunun altında kalıyordu (ancak aşağı çekince görünüyordu). `ScrollView`'a `contentInsetAdjustmentBehavior="automatic"` eklendi.
- Önizlemelerin şarkının ortasından başlaması beklenen davranış (Deezer kesiti, bkz. Deezer bulguları).
- `feat/mode1-screens` commit + push, PR açıldı.

**Sıradaki ilk iş:**
1. PR'ı merge et, `main`'i çek (`git pull`; lokal `main` geride).
2. Gerçek listeleri seç ve içe aktar (hangi Deezer playlist'i hangi temaya).
3. Mod 2.

**Hatırlatma:** API "internal error" verirse önce Docker Desktop açık mı bak (`/health` → `"db":"down"`). `npx expo start` `apps/mobile` içinde çalıştırılmalı.

## Önceki oturum (2026-11-12, gece)

**Bu oturumda yapılanlar:**
- PR #4 (şema, Deezer import, arama) ve PR #5 (Mod 1 API'si: `internal/game`, `rounds` tablosu, `POST /rounds`, `POST /rounds/{id}/guess`) merge edildi.
- Açık sorular karara bağlandı: tahmin havuzu sadece seçili liste, hesap yok (misafir, skor cihazda), günlük mod MVP sonrası.
- **Mod 1 ekranları** (`feat/mode1-screens`, commit'lenmedi):
  - Ana ekran artık listeleri gösteriyor (kapak, ad, şarkı sayısı). API'ye ulaşılamazsa hata + "Tekrar dene". `/health` ekranı kaldırıldı.
  - `play/[slug]`: "Çal" klibi baştan çalıp `clipSec`'te durduruyor; ilerleme çubuğu 16 sn ölçekli.
    Tahmin kutusu seçili listede arıyor (250 ms debounce), öneriye dokunmak tahmin; "Geç" butonu. Yanlışlar ✗ ile listeleniyor.
  - Tur bitince kapak, şarkı adı, sanatçı ve "Sıradaki şarkı". Bitince tam 30 sn önizleme çalınabiliyor.
  - Skor (liste başına: oynanan, bilinen, seri, en iyi seri) AsyncStorage'da.
  - Yeni paketler: `expo-audio`, `@react-native-async-storage/async-storage` (ikisi de Expo Go'da çalışıyor).
  - `tsc`, `expo lint` ve Android bundle'ı (`expo export`) temiz. **Telefonda henüz denenmedi.**

**Çalıştırma (her terminal açılışında):**
```powershell
# Terminal 1: API
cd C:\Users\Bartu\source\song-guess\api
go run ./cmd/api          # DATABASE_URL/PORT kökteki .env'den okunur

# Terminal 2: Mobil
cd C:\Users\Bartu\source\song-guess\apps\mobile
$env:EXPO_TOKEN = "<expo.dev'den alınan token>"
npx expo start -c
```

---

## 1. Kapsam

### Ne yapıyoruz
Tematik şarkı listeleri üzerinden oynanan bir mobil şarkı tahmin oyunu. Örnek listeler: "Türkçe Pop Karışık", "Rock Mix".
Her modda oyuncu önce bir liste seçer, sonra o listeden gelen şarkılarla oynar.
Oyunun adı ve görünümü kendimize ait olacak. Songdle'dan sadece Mod 1'in oyun mekaniğini alıyoruz.

### Mod 1 — Tek kişilik tahmin (Songdle tarzı)
Sınırsız oynanır: liste seçilir, şarkılar art arda gelir.
1. Şarkının ilk birkaç saniyesi çalınır.
2. Oyuncu arama kutusundan şarkıyı seçerek tahmin eder ya da "geç" der.
3. Her yanlış tahminde ya da geçişte klip uzar (ör. 1 → 2 → 4 → 7 → 11 → 16 sn).
4. Sınırlı hak vardır (ör. 6). Doğru bilince ya da haklar bitince şarkı açıklanır.

### Mod 2 — Şarkı Bilmece (birlikte, tek telefon)
Arkadaşlarla ya da sevgiliyle yan yana, **tek telefondan** oynanır. Sunucu ve gerçek zamanlı bağlantı gerekmez.
1. Liste seçilir, oyuncular eklenir (isimler).
2. Telefon şarkıyı çalmaya başlar. MVP'de bu Deezer önizlemesi, yani girişten değil şarkının bir kesitinden çalar. Girişten çalma ileride Spotify ile gelecek.
3. Oyuncular sesli söyler. **Şarkının adını ve sanatçısını ilk bilen**, ekranda adına dokunularak seçilir.
4. Şarkı açıklanır, puan tablosu güncellenir.
5. Belirlenen tur sayısı ya da puan sonunda oyun biter.

### Bileşenler
- **Mobil uygulama** (Expo / React Native): liste seçimi, iki mod için oyun ekranları, sonuç/puan ekranı
- **API** (Go): listeler, şarkı seçimi, tahmin kontrolü, şarkı araması
- **Veritabanı** (Postgres): şarkılar, listeler, oyunlar/skorlar
- **Şarkı kaynağı:** Deezer API (ücretsiz, 30 sn önizleme, hazır playlist'ler içe aktarılabiliyor)

### Varsayımlar (doğrulanmadı)
- `pg_trgm` Mod 1'deki tahmin kutusunun **otomatik tamamlama aramasında** kullanılacak (şarkı/sanatçı adında yazım hatasına tolerans).
- `internal/source` Deezer'dan şarkı meta verisini ve önizleme linkini çekecek.
- `internal/jobs` listeleri Deezer playlist'lerinden periyodik olarak senkronize edecek.

### Açık sorular
- [x] **Mod 1 tahmin havuzu:** Sadece seçili listenin şarkıları önerilir (`/songs/search?playlist=<slug>`). (2026-11-12)
- [x] **Hesap:** Giriş yok, misafir oynanır. Skor/seri telefonda saklanır, API'de kullanıcı tablosu yok. (2026-11-12)
- [x] **Günlük mod ve sonuç paylaşma:** MVP'den sonra. (2026-11-12)

### Deezer bulguları
- **Önizleme linkleri geçici:** URL'de `hdnea=exp=...` imzası var ve birkaç saat içinde geçersiz oluyor.
  Bu yüzden DB'de önizleme URL'si değil **Deezer track id** saklanmalı. Önizleme linki oynatma anında `GET /track/{id}` ile taze alınmalı.
- **Önizlemeler girişten başlamıyor (2026-11-09 testi):** 6 şarkıdan sadece 1'inin (Sezen Aksu - Gidiyorum) önizlemesi girişten başladı.
  Diğerleri (Tarkan, Duman, maNga, Mor ve Ötesi, Queen) şarkının ortasından bir kesit.
- Her şarkının **ISRC** kodu geliyor. Spotify'da ISRC ile aynı şarkı bulunabilir, bu yüzden şarkı tablosunda saklanacak.
- Arama ücretsiz ve anahtarsız çalışıyor (`/search?q=...`). Arama bazen remix sürümü döndürüyor (ör. Sertab Erener), listeleri playlist'ten içe aktarmak daha güvenli.

### Kapsam dışı (şimdilik)
- Kullanıcıların kendi listesini oluşturması (ileride düşünülecek, ör. Deezer playlist linki yapıştırarak)
- Günlük mod
- Mod 2'de şarkıyı girişten çalma: Spotify App Remote SDK + Premium + Expo dev build (ileride). Eşleştirme ISRC ile yapılacak.
- Mod 2'nin çok telefonlu versiyonu: oda sistemi + WebSocket, buzzer (ileride düşünülecek)

---

## 2. Teknoloji

| Katman | Seçim |
|---|---|
| API | Go 1.26, `net/http` ServeMux, `pgxpool`, `slog` (JSON) |
| Migration | goose kütüphanesi, migration'lar binary'ye gömülü (`go run ./cmd/migrate`) |
| DB | Postgres 17 (docker compose) |
| Mobil | Expo SDK 58, expo-router, React Native 0.88, TypeScript |
| Mobil stil | NativeWind 4.2.7 (Tailwind CSS 3) |
| Mobil veri | TanStack Query 5 (`src/lib/api.ts` üzerinden) |
| Mobil lint | ESLint 9 + `eslint-config-expo` (`npx expo lint`) |
| Mobil ses | `expo-audio` (klip `currentTime` ile durduruluyor) |
| Mobil depolama | AsyncStorage (Mod 1 skor/seri) |

### Repo yapısı
```
api/
  cmd/api/            giriş noktası (main.go)
  cmd/migrate/        migration'ları uygular
  cmd/import/         Deezer playlist'ini içe aktarır
  internal/config/    env + .env okuma
  internal/httpapi/   HTTP handler'lar (/health, /playlists, /songs/..., /rounds/...)
  internal/game/      Mod 1 kuralları (klip süreleri, haklar, tahmin)
  internal/store/     DB erişimi (pgx, SQL dosya içinde)
  internal/source/    Deezer istemcisi
  internal/jobs/      playlist senkronizasyonu
  db/migrations/      goose migration'ları (embed.go ile gömülü)
  db/queries/         SQL sorguları (boş, şimdilik kullanılmıyor)
apps/mobile/
  src/app/            ekranlar (expo-router): index (listeler), play/[slug] (Mod 1); _layout.tsx'te QueryClientProvider
  src/lib/api.ts      API istekleri
  src/lib/stats.ts    Mod 1 skor/seri (AsyncStorage)
  src/global.css      Tailwind direktifleri
docker-compose.yml    lokal Postgres
```

---

## 3. Durum

### Tamamlandı
- [x] Monorepo iskeleti, `.gitignore`, `.env.example`, `docker-compose.yml`
- [x] API: config, DB bağlantısı, `GET /health` (DB yoksa 503), graceful shutdown, health testi
- [x] İlk migration: `pg_trgm` eklentisi
- [x] Mobil: tek ekran, `/health` sonucunu gösteriyor (`EXPO_PUBLIC_API_URL`)
- [x] Deezer önizlemelerini birkaç gerçek şarkıyla test et → girişten başlamıyor
- [x] NativeWind kurulumu
- [x] TanStack Query kurulumu (ana ekran /health'i `useQuery` ile çekiyor)
- [x] Postgres portu 5433'e taşındı
- [x] `/health` ping hatasını logluyor, API `.env`'i kendisi okuyor
- [x] Şema: `songs`, `playlists`, `playlist_songs` (+ Türkçe harf duyarsız trigram arama)
- [x] Deezer istemcisi + playlist içe aktarma (`cmd/import`)
- [x] `GET /playlists`, `GET /songs/search`, `GET /songs/{id}/preview`
- [x] Açık sorular netleşti (Mod 1 tahmin havuzu, hesap, günlük mod)
- [x] Mod 1 API'si: `rounds` tablosu, `POST /rounds`, `POST /rounds/{id}/guess`
- [x] Mod 1 ekranları: liste seçimi, oynatıcı, tahmin kutusu, sonuç, skor/seri cihazda
- [x] Mod 1 iPhone'da test edildi (telefondan API erişimi dahil)

### Sıradaki
- [ ] Gerçek listeleri seç ve içe aktar (hangi Deezer playlist'leri hangi temaya)
- [ ] Mod 2 akışı (ekranlar + puan tablosu)

### Bilinen sorunlar / teknik borç
- `apps/mobile/.claude/settings.json` repoya girmiş, gerekmiyorsa `.gitignore`'a alınabilir.
- Kökteki `agents.md` "AGENTS.md'deki klasör yapısı"ndan bahsediyor ama ayrı bir yapı tanımı yok (yapı artık bu dosyada).
- **Mod 1'de kalan hile açığı:** Şarkı id'si artık gizli (`rounds`), ama istemci 30 sn'lik önizlemenin tamamını alıyor; klibi uygulama kesiyor. Önemli olursa sesi sunucuda kesmek gerekir (ffmpeg).
- `rounds` tablosundaki eski turlar hiç silinmiyor. Tablo büyürse periyodik temizlik eklenmeli.
- Mod 1'de şarkı seçimi tamamen rastgele; aynı oturumda aynı şarkı tekrar gelebilir.
- `fold_tr()` sadece Türkçe harfleri ve â/î/û'yu sadeleştiriyor; é, ñ gibi aksanlar sadeleşmiyor. Gerekirse `unaccent` eklenebilir.
- Her preview isteği Deezer'a gidiyor (kota: ~50 istek / 5 sn). Şimdilik yeterli, ileride kısa süreli cache düşünülebilir.
- Bazı playlist'lerde şarkıların bir kısmı çalınamıyor (`readable: false`). Rock Essentials'ta 100 şarkının 17'si; bunlar içe aktarılmıyor.
- `db/queries/` boş: SQL şimdilik `internal/store/store.go` içinde. sqlc'ye geçilirse oraya taşınır.
- Store testleri ayrı bir `songguess_test` DB'si istiyor (`TEST_DATABASE_URL`), yoksa atlanıyor. CI yok.
- Windows'ta `npx expo login` tarayıcıyla girişte çöküyor (Expo CLI 58.1.19 linki tırnaksız `cmd /c start`'a veriyor, `&` linki bölüyor). Çözüm: `$env:EXPO_TOKEN` ile access token.
- Bilgisayarın yerel IP'si değişebiliyor (DHCP); telefon API'ye ulaşamazsa önce `apps/mobile/.env`'deki IP'yi kontrol et.
- NativeWind 4.2.7 resmi olarak Expo SDK 57'ye kadar destekleniyor, biz SDK 58'deyiz. Bundle derleniyor ve stiller üretiliyor; cihazda sorun çıkarsa ilk şüpheli bu.
- Tailwind'de `darkMode: 'class'` kullanılıyor. Varsayılan `media` modu web'de çöküyor (css-interop 0.2.7'deki bug).
  Telefonda `dark:` class'ları yine sistem temasını takip ediyor, ama web'de dark mode sadece `<html>` elemanında `dark` class'ı varsa çalışıyor.
- TanStack Query için React Native'e özel `focusManager` (AppState) ve `onlineManager` (NetInfo) henüz bağlanmadı; uygulama öne gelince otomatik yenileme yok.
- `npm audit` mobil tarafta 12 orta seviye uyarı gösteriyor (bağımlılıkların bağımlılıkları); şimdilik dokunulmadı.

---

## 4. Kararlar

| Tarih | Karar | Neden |
|---|---|---|
| 2026-11-08 | Monorepo: `api/` + `apps/mobile/` | Tek repoda birlikte geliştirme |
| 2026-11-08 | Router yerine stdlib `net/http` ServeMux | Ek bağımlılık gerekmiyor |
| 2026-11-08 | goose ile migration | Basit, SQL tabanlı |
| 2026-11-09 | Oyun: Songdle tarzı mekanik + tematik listeler | Songdle'dan ayrışan nokta listeler |
| 2026-11-09 | Mod 1 önce sınırsız mod, günlük mod sonra | Liste mantığına art arda oynamak daha uygun |
| 2026-11-09 | Şarkı kaynağı: Deezer | Ücretsiz API, önizleme, hazır playlist, iyi Türkçe katalog. Spotify yeni uygulamalara önizleme vermiyor |
| 2026-11-09 | İlk sürümde listeleri biz hazırlıyoruz | Kullanıcı listeleri ileride |
| 2026-11-09 | Mod 2 "Şarkı Bilmece" eklendi | Birlikte, yan yana oynamak için |
| 2026-11-09 | Mod 2 tek telefonla başlıyor | Basit, sunucu tarafında gerçek zamanlı altyapı gerekmiyor. Oda + WebSocket ileride |
| 2026-11-09 | Mod 2 MVP'de Deezer önizlemesiyle oynanıyor | Önizlemeler girişten başlamıyor ama oyun için yeterli. Girişten çalma ileride Spotify ile |
| 2026-11-09 | NativeWind v4 (stable), v5 değil | v5 hâlâ RC ve "production için değil" diyor. v4'ün peer bağımlılıkları SDK 58 ile uyumlu |
| 2026-11-09 | Şablonun tema sistemi (ThemedText/ThemedView, constants/theme) silindi | Stil artık NativeWind class'larıyla; iki sistem birlikte tutulmayacak |
| 2026-11-10 | Lokal Postgres host portu 5433 | 5432'yi başka bir projenin (order-inventory-panel) Postgres'i kullanıyor; iki proje aynı anda çalışabilsin |
| 2026-11-09 | Şarkı tablosunda Deezer track id + ISRC saklanacak | Önizleme linkleri geçici; ISRC ileride Spotify eşleştirmesi için |
| 2026-11-10 | Migration'lar goose kütüphanesiyle, binary'ye gömülü (`cmd/migrate`) | goose CLI kurmaya gerek yok; ileride API açılışta da çalıştırabilir |
| 2026-11-10 | `.env` için kendi küçük okuyucumuz (bağımlılık yok) | 40 satır; shell'deki değişkenler önceliği koruyor |
| 2026-11-10 | Arama: `fold_tr()` + pg_trgm `word_similarity` + substring | Türkçe klavyesi olmayan kullanıcı ve yazım hataları için |
| 2026-11-10 | Bir şarkı birden çok listede olabilir (`playlist_songs`), şarkı Deezer id'siyle tekil | Listeler arası tekrar yok; yeniden içe aktarma sadece listeyi değiştirir |
| 2026-11-10 | Çalınamayan (`readable: false` / preview yok) şarkılar içe aktarılmıyor | Oyunda çalınamayacak şarkı listede olmamalı |
| 2026-11-12 | Mod 1 tahmin havuzu: sadece seçili liste | Daha kolay ve tutarlı; katalog şimdilik küçük |
| 2026-11-12 | Hesap yok, misafir oyun; skor/seri cihazda | MVP için en hızlısı, auth altyapısı gerekmiyor |
| 2026-11-12 | Günlük mod ve sonuç paylaşma MVP sonrası | Önce sınırsız Mod 1 ve Mod 2 bitsin |
| 2026-11-12 | Mod 1 turu sunucuda (`rounds`, uuid), tahmin kontrolü sunucuda | İstemci cevabı göremesin; kurallar tek yerde |
| 2026-11-12 | Klibi istemci kesiyor, sunucu tam önizleme linkini veriyor | Sunucuda ses kesmek ffmpeg ister; MVP için gereksiz |

---

## 5. Değişiklik geçmişi

| Tarih | Commit | Özet |
|---|---|---|
| 2026-11-08 | `4777e50` | İlk iskelet: Go API, Expo uygulaması, lokal Postgres |
| 2026-11-09 | `4b57acd` (PR #1, `184788c`) | PROJECT.md eklendi (kapsam, iki mod, kararlar), README GitHub için yeniden yazıldı |
| 2026-11-09 | `3382777` (PR #2, `ae0f1d1`) | Deezer önizleme testi sonucu, Mod 2 önizlemeyle kararı, track id + ISRC kararı |
| 2026-11-10 | `bad079e` (PR #3, `1018dd1`) | NativeWind + TanStack Query, şablon tema dosyaları silindi, ESLint, web dark mode düzeltmesi, Postgres portu 5433 |
| 2026-11-10 | `2721488` (PR #4, `a9dc688`) | Şema (songs, playlists, playlist_songs), Deezer istemcisi, playlist içe aktarma, `/playlists` ve `/songs` endpoint'leri, `.env` okuma, health log |
| 2026-11-12 | `72938c2` (PR #5, `6e1fbb4`) | Açık sorular karara bağlandı; Mod 1 API: `internal/game`, `rounds` tablosu, `POST /rounds`, `POST /rounds/{id}/guess` |
| 2026-11-12 | `17570a3` (`feat/mode1-screens`) | Mod 1 ekranları: liste seçimi, oynatıcı, tahmin kutusu, sonuç; skor/seri AsyncStorage'da; `expo-audio` |
| 2026-11-15 | `feat/mode1-screens` | Mod 1 iPhone'da test edildi; oyun ekranında iOS başlık çubuğu içeriği örtüyordu, düzeltildi |
