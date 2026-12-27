# Faz 6 · izinler ve eylemler

Amaç: terminale gitmeden karar verebilmek. Bu faz bittiğinde sürüm 2 tamamdır.

### 6a · İzin köprüsü (Claude Code)
- **Durum:** bitti
- **Bağlı:** 3e, 3d
- **Dal:** `task/6a-permission-bridge`
- **Oku:** `docs/05-agent-entegrasyonu.md` (bölüm 1 `--decide` kipi, bölüm 2 izin kararı, bölüm 5), `docs/07-kararlar.md` (açık soru 1)
- **Yap:**
  - Önce ölç: `PermissionRequest` hook'u beklerken terminal ne gösteriyor, hook karar vermeden çıkınca olağan soru geliyor mu, zaman aşımı nasıl davranıyor. Sonucu `docs/05` bölüm 5'e yaz.
  - Collector: `POST /v1/permission/{agent}` isteği `permission_requests` satırı açar, `permission_requested` olayı üretir ve karar gelene ya da `permission_wait` dolana kadar açık kalır.
  - `kulectl hook <agent> --decide`: cevabı bekler; `allow` / `deny` geldiyse adaptörün `PermissionResponse` çıktısını stdout'a yazar, aksi halde boş çıkar.
  - Karar verme: `app.Act(task, "allow" | "deny")` ve yeni eylem `askInTerminal` (bekleyen isteği kararsız serbest bırakır).
  - Süre dolarsa istek `expired` olur; görev `waiting / permission` kalır ve cümle `terminalde izin bekliyor` olur.
  - Ayar: `config.yaml` → `permission_bridge: on | off`, `permission_wait: 60s`. Ölçüm sonucu kötüyse varsayılanı `off` yap ve K-kararı olarak yaz.
- **Kabul:**
  - Uygulama kapalıyken `--decide` 300 ms içinde boş çıkar (agent olağan sorusunu gösterir).
  - Aynı görev için art arda gelen iki istek sırayla ele alınır; ikincisi birincinin kararını beklemez, kendi satırını açar.
  - Uzun bekleme sırasında istemci koparsa (agent kapandı) satır `expired` olur, bellek sızmaz.
  - `deny` kararında agent'a giden mesaj: `kule üzerinden reddedildi`.
- **Doğrula:** `go test -race ./internal/collector/... ./cmd/kulectl/... ./internal/agents/claude/...`
- **Not:** Gerçek etkileşimli Claude Code oturumunda ret, zaman aşımı ve terminalden vazgeçme denendi. **İzin ver** gerçek Claude Code'da denenmedi (onay kullanıcıya ait), sahte istekle test edildi. Açık bir istek varken gelen `tool_used` olayları yok sayılır: paralel alt agent'ın işi, isteğin cevaplandığı anlamına gelmez.

### 6b · İzin köprüsü (Codex)
- **Durum:** bitti
- **Bağlı:** 6a
- **Dal:** `task/6b-codex-permission`
- **Oku:** `docs/05-agent-entegrasyonu.md` (bölüm 3 izin kararı)
- **Yap:**
  - 6a'daki köprüyü Codex adaptörüne bağla. Giriş yükünden gösterilecek satırı üret (komut ya da dosya).
  - Aynı ölçümü Codex için yap ve `docs/05`'e yaz.
  - Fark varsa (ör. Codex birden fazla hook'un kararını birleştiriyor: biri reddederse ret geçerli) bunu adaptörde ele al, köprüde değil.
- **Kabul:**
  - Gerçek Codex oturumunda izin ver ve reddet uygulamadan çalışır.
  - Köprü kodu (`internal/collector`) içinde agent adına göre dallanma yoktur.
- **Doğrula:** `go test ./internal/agents/codex/... ./internal/collector/...`
- **Not:** Gerçek Codex 0.180.0 ve yerel sahte modelle, iki paralel istekte önce izin ver sonra reddet uygulamadan çalıştı. Codex girişi bu makinede geçersiz olduğu için gerçek modelle denenmedi.

### 6c · Görev eylemleri
- **Durum:** bitti
- **Bağlı:** 5d
- **Dal:** `task/6c-actions`
- **Oku:** `docs/05-agent-entegrasyonu.md` (bölüm 4 eylemler tablosu), `docs/04-durum-makinesi.md` (`user_action` satırları)
- **Yap:**
  - `app.Act` içindeki "henüz yok" eylemlerini uygula:
    - `openTerminal`: varsayılan terminalde `tmux attach`. Terminal seçimi `config.yaml` (`terminal: Terminal | iTerm | Ghostty | ...`); tanınmayan değer için komut şablonu.
    - `stop`, `retry` (kontrol çıktısının son 40 satırıyla), `rerun`, `startNow`, `markDone`, `runVerify`.
    - `openDiff`: `git diff <taban>...<dal>` çıktısını döner; arayüz 6d'de gösterir.
    - `openLog`: son kontrol logunun içeriğini döner.
    - `changeAgent`: yalnızca başlamamış görevde; veritabanında değiştirir, `kule.yaml` dosyasına dokunmaz ve bunu kullanıcıya söyler.
  - Her eylem durum makinesinden `user_action` olayı olarak geçer; doğrudan durum yazılmaz.
  - Geçersiz eylem (ör. `done` görevde `allow`) anlaşılır hata döner.
- **Kabul:**
  - Her eylem için "hangi durumlarda geçerli" tablosu testte vardır ve `docs/06` düğme tablosuyla uyumludur.
  - `stop` worktree ve dalı silmez.
  - `retry` yaşayan oturuma mesaj yollar, ölü oturumda yenisini açar (ikisi de test edilmiştir).
- **Doğrula:** `go test -race ./internal/...`
- **Not:** Eylem tablosu `internal/engine/act_test.go` içinde. Aynı görevin oturum işleri sırayla yürür; "durdur, hemen yeniden başlat" yeni oturumu öldürmesin. Kule dışında açılmış oturumda `terminale git` ve `tekrar dene` anlaşılır hata verir.

### 6d · Eylemleri arayüze bağla
- **Durum:** bitti
- **Bağlı:** 6a, 6c
- **Dal:** `task/6d-ui-actions`
- **Oku:** `docs/06-arayuz.md` (sıra sende paneli, seçili görev paneli, menü çubuğu)
- **Yap:**
  - Sıra sende satırlarındaki ve seçili görev panelindeki düğmeler gerçek eylemlere bağlanır; menü çubuğu penceresindekiler de.
  - İzin bekleyen görevde üçüncü, sessiz bir seçenek: `terminalde sor`.
  - Diff ve log görüntüleyici: seçili görev panelinin yerine açılan tam yükseklikte panel; monospace, satır numarası, eklenen/silinen satır için `--ok` / `--fail` renkli işaret (zemin boyama yok). `esc` ile kapanır.
  - Eylem sürerken düğme devre dışı kalır ve metni değişir (`izin veriliyor…`); hata alt çubukta görünür.
  - İzin isteği süresi dolmak üzereyse (son 10 sn) satırda kalan süre görünür.
- **Kabul:**
  - Senaryo fare ve klavyeyle ayrı ayrı çalışır: izin ver, reddet, kontrolü çalıştır, tekrar dene, diff'i aç, bitti say.
  - Çift tıklama aynı eylemi iki kez göndermez.
  - Gerçek iki agent'la tam plan (3 faz, 6 görev) baştan sona, terminale yalnızca merak için bakarak tamamlanır. Sonucu ve takılan yerleri **Not**'a yaz.
- **Doğrula:** `go test ./... && (cd frontend && npm test -- --run && npm run build) && task build`
- **Not:** 3 faz 6 görevlik plan baştan sona pencereden tamamlandı: iki izin, bir kırık kontrol (tekrar dene), bir "bitirdim" demeden duran görev, bir kontrol komutsuz görev. Agent'lar gerçek hook'ları, tmux'u ve worktree'leri kullanan betiklerdi; gerçek Claude Code ve Codex modelleriyle tam plan koşulmadı (Codex girişi geçersiz, Claude Code'da izin onayı kullanıcıya ait). Takılan yer olmadı.
