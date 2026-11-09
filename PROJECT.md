# song-guess — Proje Durumu

> İkimizin çalışma notu. **Her commit'ten sonra güncellenir.**
> Kurulum ve çalıştırma adımları için: [README.md](README.md).

**Son güncelleme:** 2026-11-09 · **Son commit:** `184788c`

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
- [ ] **Mod 1 tahmin havuzu:** Otomatik tamamlama sadece seçili listenin şarkılarını mı önerecek (daha kolay), yoksa tüm kataloğu mu (daha zor)?
- [ ] **Hesap:** Giriş zorunlu mu, misafir oynanabilir mi? Skor/seri (streak) tutulacak mı?
- [ ] Günlük mod ("listenin günün şarkısı") ve sonuç paylaşma ileride eklenecek mi?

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
| Migration | goose (`api/db/migrations`) |
| DB | Postgres 17 (docker compose) |
| Mobil | Expo SDK 58, expo-router, React Native 0.88, TypeScript |
| Planlanan | NativeWind, TanStack Query |

### Repo yapısı
```
api/
  cmd/api/            giriş noktası (main.go)
  internal/config/    env'den ayar okuma
  internal/httpapi/   HTTP handler'lar (/health)
  internal/game/      oyun mantığı (boş)
  internal/store/     DB erişimi (boş)
  internal/source/    şarkı kaynağı entegrasyonu (boş)
  internal/jobs/      arka plan işleri (boş)
  db/migrations/      goose migration'ları
  db/queries/         SQL sorguları (boş)
apps/mobile/          Expo uygulaması (src/app/index.tsx tek ekran)
docker-compose.yml    lokal Postgres
```

---

## 3. Durum

### Tamamlandı
- [x] Monorepo iskeleti, `.gitignore`, `.env.example`, `docker-compose.yml`
- [x] API: config, DB bağlantısı, `GET /health` (DB yoksa 503), graceful shutdown, health testi
- [x] İlk migration: `pg_trgm` eklentisi
- [x] Mobil: tek ekran, `/health` sonucunu gösteriyor (`EXPO_PUBLIC_API_URL`)

### Sıradaki
- [ ] NativeWind kurulumu
- [ ] TanStack Query kurulumu
- [x] Deezer önizlemelerini birkaç gerçek şarkıyla test et → girişten başlamıyor
- [ ] Açık soruları netleştir → ilk tablo şeması (şarkılar, listeler, liste–şarkı)
- [ ] Deezer entegrasyonu: playlist içe aktarma
- [ ] Mod 1 akışı (API + ekranlar)
- [ ] Mod 2 akışı (ekranlar + puan tablosu)

### Bilinen sorunlar / teknik borç
- `apps/mobile/.claude/settings.json` repoya girmiş, gerekmiyorsa `.gitignore`'a alınabilir.
- Kökteki `agents.md` "AGENTS.md'deki klasör yapısı"ndan bahsediyor ama ayrı bir yapı tanımı yok (yapı artık bu dosyada).
- API `.env` dosyasını kendisi okumuyor; env değişkenleri elle set ediliyor.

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
| 2026-11-09 | Şarkı tablosunda Deezer track id + ISRC saklanacak | Önizleme linkleri geçici; ISRC ileride Spotify eşleştirmesi için |

---

## 5. Değişiklik geçmişi

| Tarih | Commit | Özet |
|---|---|---|
| 2026-11-08 | `4777e50` | İlk iskelet: Go API, Expo uygulaması, lokal Postgres |
| 2026-11-09 | `4b57acd` (PR #1, `184788c`) | PROJECT.md eklendi (kapsam, iki mod, kararlar), README GitHub için yeniden yazıldı |
| 2026-11-09 | `docs/deezer-preview-findings` branch'i | Deezer önizleme testi sonucu, Mod 2 önizlemeyle kararı, track id + ISRC kararı |
