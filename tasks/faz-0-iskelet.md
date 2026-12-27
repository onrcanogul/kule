# Faz 0 · iskelet

Amaç: derlenen boş bir uygulama ve herkesin üzerine yazacağı ortak tipler.

### 0a · Depo ve Wails iskeleti
- **Durum:** bitti
- **Bağlı:** yok
- **Dal:** `task/0a-skeleton`
- **Oku:** `docs/02-mimari.md` (teknoloji seçimi, dizin yapısı, iki ikili dosya), `CLAUDE.md`
- **Yap:**
  - Wails v3'ün güncel kararlı sürümünü kontrol et, kur, React + TypeScript şablonuyla projeyi oluştur. Sürümü `go.mod` içinde sabitle.
  - Dizin yapısını `docs/02` içindeki gibi kur: `cmd/kule`, `cmd/kulectl`, `internal/` altında boş paketler (her birinde paket yorumu olan bir `doc.go`), `frontend/`, `testdata/`.
  - `cmd/kulectl`: alt komut iskeleti (`hook`, `run`, `status`, `plan validate`, `install-hooks`, `task done`); hepsi şimdilik "henüz yok" yazıp 0 ile çıkar. `--version` çalışır.
  - Sonraki görevlerin ihtiyaç duyacağı bağımlılıkları şimdi ekle: `modernc.org/sqlite`, `gopkg.in/yaml.v3`; arayüzde test için `vitest` ve `@testing-library/react`.
  - `Taskfile.yml`: `dev`, `build`, `test`, `lint`.
  - `.gitignore`: derleme çıktıları, `node_modules`, `.kule/`.
  - JetBrains Mono woff2 dosyalarını (400, 500, 700) `frontend/public/fonts/` altına koy, lisans dosyasıyla birlikte.
  - Pencere açıldığında `--bg` renginde boş bir sayfa ve ortada "kule" yazısı görünsün.
- **Kabul:**
  - `task dev` pencereyi açar.
  - `go build ./...` uyarısız geçer; `kulectl --version` sürüm basar.
  - `internal/` altındaki hiçbir paket (`internal/app` dışında) Wails'i import etmez; bunu denetleyen bir test ya da lint kuralı vardır.
  - `CLAUDE.md` içindeki "Komutlar" bölümü gerçek komutlarla eşleşir.
- **Doğrula:** `go build ./... && go vet ./... && go test ./... && (cd frontend && npm run build)`
- **Not:** Wails v3.2.0. Go 1.27 yüzünden en düşük macOS 13. Çıplak `go build ./...` Wails'in kendi `-mmacosx-version-min=10.13` bayrağı yüzünden bağlayıcı uyarısı basar; `task` komutları `CGO_LDFLAGS` ile bunu susturur. JetBrains Mono v2.304.

### 0b · Ortak sözleşme ve örnek veri
- **Durum:** bitti
- **Bağlı:** 0a
- **Dal:** `task/0b-contract`
- **Oku:** `docs/03-veri-modeli.md` (bölüm 3), `docs/04-durum-makinesi.md` (durumlar), `design/README.md`, `design/kaynak/ana-pencere.dc.html` (sondaki script bloğu)
- **Yap:**
  - `internal/snapshot`: `PlanSnapshot` ve alt tipleri, `json` etiketleriyle. `TaskStatus` ve `ActionId` sabitleri.
  - `frontend/src/types/snapshot.ts`: aynı tiplerin TypeScript karşılığı.
  - `testdata/snapshot.json`: tasarımdaki örnek veri (shop-api, 4 faz, 9 görev; 1a ve 2a bitti, 1b kontrol sende, 2b izin bekliyor, 3a çalışıyor, 4a kontrol kaldı, 1c/2c/3b sırada).
  - Go testi: `snapshot.json` okunur, tipe çözülür, yeniden yazılır; bilinmeyen alan varsa test kalır (`DisallowUnknownFields`).
  - Arayüz testi: aynı dosya TypeScript tipine uyar (çalışma anında basit bir şekil denetimi yeterli).
- **Kabul:**
  - Go ve TypeScript tiplerinde alan adları birebir aynı.
  - Örnek veri ekran görüntüsündeki her metni üretmeye yeter: sıra sende cümleleri, düğme eylemleri, "1b bitince başlar" bilgisi.
- **Doğrula:** `go test ./internal/snapshot/... && (cd frontend && npm test -- --run snapshot)`
- **Not:** Sözleşmeye sonraki görevlerin ihtiyaç duyduğu alanlar şimdiden eklendi (`problem`, `projects`, `unmatchedSessions`, `environment`, `attention.kind`); bkz. K-09, K-10.
