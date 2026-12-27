# Faz 7 · ürünleştirme

Amaç: başkasının da kurup kullanabileceği hale getirmek. 7a ve 7c sürüm 1 ile birlikte de çıkarılabilir.

### 7a · Proje ekleme
- **Durum:** bitti
- **Bağlı:** 2d, 1a
- **Dal:** `task/7a-projects`
- **Oku:** `docs/06-arayuz.md` (üst satır, kenar durumları), `docs/03-veri-modeli.md` (bölüm 1)
- **Yap:**
  - `proje ekle`: klasör seçici. Seçilen klasör git deposu değilse açıkla ve ekleme.
  - `kule.yaml` yoksa: yorumlarla açıklanmış iki fazlı bir örnek dosya oluşturmayı öner.
  - Üst satırdaki proje adı bir menü açar: projeler listesi, `proje ekle`, `projeyi kaldır` (yalnızca listeden; dosyalara dokunmaz).
  - Son açık proje hatırlanır. 2d'deki geçici `config.yaml` okuması kaldırılır.
  - Başkasının deposu ilk kez eklendiğinde `verify` komutlarını göster ve çalıştırmadan önce onay al (`docs/02` güvenlik notları).
- **Kabul:**
  - İki proje arasında geçişte her birinin plan durumu korunur.
  - Proje klasörü taşınmış ya da silinmişse anlaşılır hata ve `kaldır` seçeneği.
- **Doğrula:** `go test ./internal/... && (cd frontend && npm test -- --run && npm run build)`
- **Not:** Onay plan bazında ve komutların özetiyle tutulur; komut değişince yeniden sorulur. Onaysız planda yalnızca kontroller değil görev başlatma da kapalıdır, çünkü görev metinleri de aynı dosyadan gelir. Klasör seçici penceresi elle denenmedi (sistem penceresi).

### 7b · İlk kurulum
- **Durum:** bitti
- **Bağlı:** 3d, 7a
- **Dal:** `task/7b-onboarding`
- **Oku:** `docs/05-agent-entegrasyonu.md` (ayar dosyaları, Codex güven adımı), `docs/06-arayuz.md` (kenar durumları: hook'lar kurulu değil)
- **Yap:**
  - Hook durumu denetimi: her agent için "kurulu mu" (ayar dosyasında kule girdisi var mı) ve "çalışıyor mu" (son 24 saatte olay geldi mi).
  - Bağlama akışı: `bağla` düğmesi `install-hooks` mantığını çalıştırır, ne değiştiğini (dosya yolu, yedek yolu) gösterir.
  - Codex için ek adım: `codex'i aç, /hooks yaz ve kule hook'larına güven` talimatı ve ilk olay gelene kadar `bekleniyor` göstergesi.
  - `kulectl` ikilisinin `PATH` üzerinde olup olmadığı denetlenir; değilse hook komutu tam yolla yazılır.
  - tmux denetimi (sürüm 2 özellikleri için): yoksa `brew install tmux` önerisi; yokluğu sürüm 1 özelliklerini engellemez.
  - Bu ekranın tasarımı yok: `docs/06` token ve panel kurallarıyla, sade bir dikey adım listesi olarak yap.
- **Kabul:**
  - Temiz bir kullanıcı hesabında (agent ayar dosyaları yokken) akış hatasız tamamlanır.
  - Kullanıcının mevcut hook'ları bozulmaz; `bağlantıyı kaldır` kurulum öncesi hale döner.
- **Doğrula:** `go test ./... && (cd frontend && npm test -- --run && npm run build)`
- **Not:** Temiz bir ev dizininde (agent ayar dosyaları yokken) bağla ve bağlantıyı kaldır pencereden denendi; dosyalar kurulum öncesine döndü. `hook` alanı `agents` yerine `environment.hooks` altında: plan yokken de iki agent'ın durumu gerekiyor. Codex'in /hooks güven adımı kullanıcıya ait, daha önce yalıtılmış bir CODEX_HOME'da doğrulandı.

### 7c · Paketleme
- **Durum:** bitti
- **Bağlı:** 4a
- **Dal:** `task/7c-packaging`
- **Oku:** Wails v3 paketleme dokümanı, `docs/07-kararlar.md` (V-02, açık soru 6)
- **Yap:**
  - Uygulama ikonu ve menü çubuğu şablon ikonu. Yön: `docs/06` ile uyumlu, sade; `--accent` renkte tek bir işaret.
  - `task build` evrensel (arm64 + amd64) `.app` üretir; `kulectl` paketin içine girer.
  - İlk açılışta `kulectl` için `/usr/local/bin` ya da `~/.local/bin` altına bağlantı oluşturmayı öner.
  - Sürüm numarası tek yerden gelir (git etiketi → derleme bayrağı); `kule` ve `kulectl --version` aynı değeri basar.
  - `task dist`: `.dmg` ya da `.zip`.
  - İmzalama ve notarization bu görevin dışında; neler gerektiğini `docs/07` açık soru 6'nın altına yaz.
- **Kabul:**
  - Üretilen `.app` derleme araçları kurulu olmayan bir makinede açılır (yazı tipleri dahil hiçbir şey ağdan yüklenmez).
  - `kulectl` paket içinden çalışır.
- **Doğrula:** `task build && task dist`
- **Not:** `.dmg` içinden açılan uygulama boş bir ortamla (PATH=/usr/bin:/bin) çalıştı; sistem dışı kitaplık bağı yok, yazı tipleri pakette. Derleme araçları olmayan ayrı bir makinede denenmedi. Henüz git etiketi yok, sürüm `0.0.0-<commit>` görünür; `git tag v0.1.0` yeterli.

### 7d · Plan düzenleme ekranı
- **Durum:** bekliyor (tasarım bekliyor)
- **Bağlı:** 7a
- **Dal:** `task/7d-plan-editor`
- **Oku:** `docs/07-kararlar.md` (açık soru 4)
- **Yap:**
  - **Bu görev tasarım hazır olmadan başlamaz.** Tasarım `design/` altına eklendiğinde bu bölümü doldur.
  - Beklenen kapsam: faz ve görev ekleme/silme/sıralama, görev başlığı, prompt, agent ve kontrol komutu düzenleme, bağımlılık seçimi; değişiklikler `kule.yaml` dosyasına yorumları koruyarak yazılır.
- **Kabul:** tasarımla birlikte yazılacak.
- **Doğrula:** tasarımla birlikte yazılacak.
- **Not:**
