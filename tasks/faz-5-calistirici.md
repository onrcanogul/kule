# Faz 5 · çalıştırıcı

Amaç: kule'nin planı kendisinin yürütmesi. Sürüm 2'nin ilk yarısı.

Bu faza başlamadan önce `docs/07-kararlar.md` içindeki V-01 (tmux), V-02 (yalnızca macOS) ve V-04 (worktree) varsayılanlarının onaylandığından emin ol.

### 5a · Worktree ve oturum yöneticisi
- **Durum:** bitti
- **Bağlı:** 1b
- **Dal:** `task/5a-sessions`
- **Oku:** `docs/05-agent-entegrasyonu.md` (bölüm 4), `docs/02-mimari.md` (yerel dosyalar)
- **Yap:**
  - `internal/runner/worktree`: `Create(project, task, base) (path, branch, error)`, `Remove`, `Exists`. Yol `<proje>/.kule/worktrees/<görev>`, dal `task/<görev>-<kısa-ad>`. Kısa ad başlıktan türetilir (küçük harf, ASCII, tire).
  - `.kule/` proje `.gitignore` dosyasında yoksa eklenmesini öner (kendiliğinden ekleme, sor).
  - `internal/runner/session`: tmux sarmalayıcı. `Start(name, dir, env, cmd)`, `IsAlive`, `Kill`, `SendKeys`, `AttachCommand`. Oturum adı `kule-<plan>-<görev>`.
  - tmux yoksa ya da sürüm `-e` bayrağını desteklemiyorsa anlaşılır hata ve kurulum önerisi.
  - Komutlar bir `Exec` arayüzü üzerinden çalışır; testlerde sahte uygulama kullanılır. Gerçek git ve tmux ile çalışan testler `-tags=integration` arkasında.
- **Kabul:**
  - Worktree zaten varsa yeniden oluşturmaz, mevcut olanı döner.
  - Kirli bir worktree `Remove` ile silinmez; hata döner.
  - Oturum adı ve dal adı için girdi temizliği test edilmiştir (boşluk, Türkçe karakter, uzun başlık).
- **Doğrula:** `go test ./internal/runner/... && go test -tags=integration ./internal/runner/...`
- **Not:** Yarıda kalan başlatmayı geri alma (`Undo`) da burada. Oturum mesajı `send-keys` yerine tmux tamponundan yapıştırılır; satır sonu mesajı erken göndermesin. tmux tek komutu 16 KB ile sınırladığı için çok uzun prompt anlaşılır hata verir.

### 5b · Agent başlatıcılar ve "bitti" bildirimi
- **Durum:** bitti
- **Bağlı:** 5a, 3b, 3c
- **Dal:** `task/5b-launchers`
- **Oku:** `docs/05-agent-entegrasyonu.md` (bölüm 2 ve 3 "başlatma", bölüm 4), `docs/04-durum-makinesi.md` (neden `turn_completed` tek başına bitti değil)
- **Yap:**
  - Önce `claude --help` ve `codex --help` çıktılarından etkileşimli kipte ilk prompt'un nasıl verildiğini doğrula; sonucu `docs/05`'e yaz.
  - Adaptörlere `LaunchCommand(task, workdir) []string`. Komut şablonu `config.yaml` içinden ezilebilir (`agents.claude.command`).
  - Prompt son eki: `docs/05` bölüm 4'teki metin, görev kimliği ve kontrol komutuyla.
  - `runner.Launch(task)`: worktree → Claude Code için worktree'ye `.claude/settings.local.json` → tmux oturumu. Görev satırına `branch`, `worktree`, oturuma `tmux_name` yazılır.
  - `kulectl task done`: `KULE_TASK_ID` ile collector'a `POST /v1/tasks/{id}/done`; `done_reported` olayı üretir. Ortam değişkeni yoksa `cwd`'den görevi bulmayı dener; bulamazsa hata mesajı ve 1 kodu.
  - `runner.SendPrompt(task, text)`: yaşayan oturuma `SendKeys`; oturum ölmüşse yenisini başlatır.
- **Kabul:**
  - Prompt içindeki tırnak, satır sonu ve `$` karakterleri kabuğa sızmadan agent'a ulaşır (argüman listesiyle çalıştır, kabuk dizgisiyle değil).
  - Başlatma herhangi bir adımda başarısız olursa yarım kalan worktree ve oturum temizlenir ve görev `ready` durumuna döner.
  - Sahte `Exec` ile tüm adımların sırası test edilmiştir.
- **Doğrula:** `go test ./internal/runner/... ./internal/agents/... ./cmd/kulectl/...`
- **Not:** `LaunchCommand` yerine var olan `agents.Command` kullanıldı. Uç nokta `/v1/tasks/done`; kimlik başlıkta gider, çünkü görev çoğu zaman dizinden bulunuyor. Etkilerin çalıştırılması 5d'de.

### 5c · Kontrol koşucusu
- **Durum:** bitti
- **Bağlı:** 1d
- **Dal:** `task/5c-verify`
- **Oku:** `docs/04-durum-makinesi.md` (geçiş tablosu, `verifying`), `docs/02-mimari.md` (güvenlik notları)
- **Yap:**
  - `internal/runner/verify`: görevin `verify_cmd` komutunu worktree içinde `sh -c` ile çalıştırır. Worktree yoksa proje kökünde.
  - Çıktı `.kule/verify/<görev>-<zaman>.log` dosyasına akar; `verify_runs` satırı açılıp kapanır.
  - Zaman aşımı (`config.yaml`, varsayılan 10 dk); aşılırsa süreç grubu öldürülür ve sonuç `kaldı`.
  - Özet üretimi: çıkış kodu 0 → `geçti`; değilse son anlamlı satırlardan kısa özet (ör. `2 test kırık`). Go test çıktısı için basit bir sayaç; tanınmayan çıktıda `çıkış kodu {n}`.
  - Olaylar: `verify_started`, `verify_passed` / `verify_failed`.
  - Aynı görev için aynı anda tek kontrol çalışır.
- **Kabul:**
  - Uzun çıktı (10 MB) belleği şişirmeden dosyaya yazılır.
  - Zaman aşımında alt süreçler de ölür (test: `sleep` başlatan komut).
  - Özet üretici Go, npm ve bilinmeyen çıktı örnekleriyle test edilmiştir.
- **Doğrula:** `go test -race ./internal/runner/...`
- **Not:** Koşucu ve özet burada; `verify_runs` satırı ile olaylar 5d'de motora bağlanıyor. Komut bitince arkada bıraktığı süreçler de kapatılır.

### 5d · Zamanlayıcı
- **Durum:** bitti
- **Bağlı:** 5b, 5c, 3e
- **Dal:** `task/5d-scheduler`
- **Oku:** `docs/04-durum-makinesi.md` (zamanlayıcı kuralları, geçiş tablosu)
- **Yap:**
  - `internal/runner/scheduler`: karar kısmı saf fonksiyon: `Decide(plan, tasks) []Decision` (`Launch` / `Queue`). Beş kuralın hepsi burada.
  - Yürütme kısmı: 3e'deki `Schedule`, `Launch`, `RunVerify`, `KillSession`, `SendPrompt` etkilerini gerçek işlemlere bağlar.
  - Plan durumu: `idle → running ↔ paused`. `planı başlat` ilk `Schedule`'ı tetikler.
  - Uygulama yeniden açıldığında: veritabanında `running` görünen ama tmux oturumu ölmüş görevler `waiting / session_closed` olur; yaşayan oturumlar olduğu gibi devralınır.
  - `max_parallel` ya da `auto_advance` değiştiğinde yeniden karar verilir.
- **Kabul:**
  - `Decide` için tablo güdümlü test: duraklatılmış plan, dolu yuvalar, `auto_advance` kapalı, sınır düşürülmüş, kalan görev.
  - Sınır 1 iken iki faz hazır olduğunda faz sırası küçük olan başlar, diğeri `queued` olur.
  - Bir görev `failed` olduğunda bağlıları başlamaz, başka fazlar devam eder.
  - Yeniden açılış senaryosu test edilmiştir.
- **Doğrula:** `go test -race ./internal/runner/... ./internal/...`
- **Not:** Zamanlayıcı ve etkiler `internal/engine/run.go` içinde bağlı; testler sahte runner ile. Ölü oturum denetimi yalnızca açılışta değil, 15 saniyede bir de yapılıyor. Görev başlatılamazsa bildirim gider.

### 5e · Plan kontrollerini bağla
- **Durum:** bitti
- **Bağlı:** 5d, 2d
- **Dal:** `task/5e-plan-controls`
- **Oku:** `docs/06-arayuz.md` (plan paneli, kenar durumları)
- **Yap:**
  - Plan panelindeki sayaç, anahtar, `planı başlat` / `duraklat` / `devam et` düğmeleri gerçek zamanlayıcıya bağlanır.
  - `planı düzenle`: `kule.yaml` dosyasını varsayılan düzenleyicide açar. Dosya değiştiğinde plan yeniden yüklenir (dosya izleme); hata varsa "plan hatalı" ekranı.
  - `queued` görev kartı: `yuva bekliyor`.
  - Duraklatılmışken panelde tek satır açıklama: `duraklatıldı: çalışan agent'lar devam eder, yeni görev başlamaz.`
  - `boşluk` kısayolu.
- **Kabul:**
  - Sınır artırıldığında bekleyen görev 1 sn içinde başlar.
  - Hatalı kaydedilen `kule.yaml` çalışan planı bozmaz; hata düzelince kaldığı yerden devam eder.
- **Doğrula:** `go test ./internal/... && (cd frontend && npm test -- --run && npm run build)`
- **Not:** Gerçek tmux ve worktree'lerle, hook'ları gerçek `kulectl` üzerinden yollayan sahte bir agent'la üç görevlik demo plan baştan sona kendi kendine tamamlandı. Bu denemede bulunan iki hata düzeltildi: tmux `-e PATH` değerini yok sayıyordu, aynı anda başlayan görevler `.git/info/exclude` dosyasında birbirini eziyordu. Biten görevin tmux oturumu açık kalır, yuva tutmaz.
