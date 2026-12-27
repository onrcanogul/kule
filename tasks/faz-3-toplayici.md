# Faz 3 · toplayıcı ve hook'lar

Amaç: gerçek agent oturumlarından gelen olayların görev durumuna dönüşmesi. Bu faz bittiğinde sürüm 1'in çekirdeği çalışır.

Adaptör görevlerine (3b, 3c) başlamadan önce `docs/05` başındaki resmi doküman bağlantılarını yeniden oku; hook sistemleri sık değişiyor.

### 3a · Collector
- **Durum:** bitti
- **Bağlı:** 1b
- **Dal:** `task/3a-collector`
- **Oku:** `docs/02-mimari.md` (collector, güvenlik notları), `docs/05-agent-entegrasyonu.md` (bölüm 1)
- **Yap:**
  - `internal/collector`: `127.0.0.1:<port>` üzerinde HTTP sunucusu. Port `config.yaml`'dan, varsayılan 4317.
  - Belirteç: ilk açılışta `~/.kule/token` üretilir (`0600`); her istekte `Authorization: Bearer` denetlenir, sabit zamanlı karşılaştırma.
  - `POST /v1/events/{agent}`: gövdeyi ham haliyle `events` tablosuna yazar (`kind = "raw"`), sonra kayıtlı bir işleyiciye (`Handler` arayüzü) verir. İşleyici 3e'de bağlanacak; şimdilik boş.
  - `GET /v1/health`.
  - Gövde boyutu sınırı (1 MB), yöntem denetimi, bilinmeyen agent için 404.
  - Spool: açılışta `~/.kule/spool/events.jsonl` satır satır okunur, aynı yoldan işlenir, dosya boşaltılır. Bozuk satır atlanır ve loglanır.
  - Port doluysa anlaşılır bir hata döner (arayüz bunu şerit olarak gösterecek).
- **Kabul:**
  - Belirteçsiz ya da yanlış belirteçli istek 401 alır ve hiçbir şey yazılmaz.
  - Loopback dışı arayüze bağlanmadığını doğrulayan test vardır.
  - Spool dosyasındaki 1000 olay açılışta sırası korunarak içeri alınır.
- **Doğrula:** `go test -race ./internal/collector/...`
- **Not:** Aynı olayın iki kez gelmesi `X-Kule-Event` kimliğiyle engellenir. Spool ortak `internal/spool` paketinde (kulectl yazar, collector okur). Yorumlanamadan kalan ham olaylar açılışta yeniden işlenir.

### 3b · Claude Code adaptörü
- **Durum:** bitti
- **Bağlı:** 1c
- **Dal:** `task/3b-claude-adapter`
- **Oku:** `docs/05-agent-entegrasyonu.md` (bölüm 2 ve 5), https://code.claude.com/docs/en/hooks
- **Yap:**
  - Önce gerçek veri topla: geçici bir hook ile (stdin'i dosyaya yazan tek satırlık betik) kısa bir Claude Code oturumu çalıştır ve her olay türünden bir yükü `testdata/hooks/claude/` altına kaydet. İçindeki kişisel yolları ve prompt metinlerini sadeleştir.
  - `internal/agents/claude`: `Normalize(raw) (state.Event, error)`. Eşleme `docs/05` tablosundaki gibi.
  - Olay özeti (`summary`): arayüzde tek satır görünecek metin. `PostToolUse` → araç adı; `PermissionRequest` → `Bash` için komut, dosya araçları için yol.
  - `PermissionResponse(decision)`: `docs/05`'teki JSON.
  - `HookConfig()`: ayar dosyasına yazılacak `hooks` nesnesini üretir (dosyaya yazma 3d'de).
  - Bilinmeyen olay adı hata değildir; `kind = "ignored"` döner.
- **Kabul:**
  - `testdata/hooks/claude/` altındaki her yük için bir normalize testi vardır.
  - `docs/05` bölüm 5'teki Claude Code maddelerinden bu görevde sınananlar işaretlenmiş ve sonuç dokümana yazılmıştır (özellikle `Stop` yükündeki son mesaj alanı).
  - Paket `internal/state` dışında hiçbir iç pakete bağlı değildir.
- **Doğrula:** `go test ./internal/agents/claude/...`
- **Not:** Yükler gerçek `claude -p` (haiku) oturumundan. Etkileşimli oturum klasör güveni istediği için açılmadı; bu onay kullanıcıya ait. İki agent'ta aynı olan JSON `internal/agents/hookjson` içinde; adaptör bunun ve `internal/state`'in dışında iç pakete bağlı değil.

### 3c · Codex adaptörü
- **Durum:** bitti
- **Bağlı:** 1c
- **Dal:** `task/3c-codex-adapter`
- **Oku:** `docs/05-agent-entegrasyonu.md` (bölüm 3 ve 5), https://developers.openai.com/codex/hooks
- **Yap:**
  - 3b ile aynı kapsam, Codex için: örnek yükleri `testdata/hooks/codex/` altına topla, `Normalize`, `PermissionResponse`, `HookConfig`.
  - Hook güveni: kullanıcı düzeyi `hooks.json` kurulup `/hooks` ile güvenildikten sonra farklı dizinlerde açılan oturumlarda hook'ların çalışıp çalışmadığını sına.
- **Kabul:**
  - Her örnek yük için normalize testi vardır.
  - Güven davranışı `docs/05` bölüm 5'e yazılmıştır. Beklenenden farklıysa (her dizinde yeniden onay isteniyorsa) V-05 kararını `docs/07` içinde güncelle.
  - 3b ile aynı arayüzü (`agents.Adapter`) uygular.
- **Doğrula:** `go test ./internal/agents/codex/...`
- **Not:** Bu makinedeki Codex girişi geçersiz ve `/opt/homebrew` kurulumunun yerel ikilisi eksik; yükler ayrı bir `codex` 0.180.0 kopyasından, yerel sahte model sunucusuyla alındı. Hook ve klasör güveni etkileşimli kipte sınandı, worktree'lerde yeniden sorulmuyor (V-05 geçerli).

### 3d · `kulectl hook`, `run`, `install-hooks`
- **Durum:** bitti
- **Bağlı:** 3a
- **Dal:** `task/3d-kulectl-hook`
- **Oku:** `docs/05-agent-entegrasyonu.md` (bölüm 1, 2, 3; `kulectl hook` sözleşmesi)
- **Yap:**
  - `kulectl hook <agent>`: sözleşmedeki beş kural. Collector'a 300 ms zaman aşımıyla POST; olmazsa spool dosyasına kilitli ekleme.
  - `kulectl run <görev> [-- komut]`: `KULE_TASK_ID` ve `KULE_PLAN_ID` ortamıyla görevin agent'ını bulunduğu dizinde çalıştırır (`exec`). Plan, bulunduğu dizinden yukarı doğru `kule.yaml` aranarak bulunur.
  - `kulectl install-hooks [--agent claude|codex] [--scope project|user]` ve `uninstall-hooks`: ayar dosyasını okur, yedeğini alır (`.kule-yedek-<zaman>`), yalnızca kule girdilerini ekler/kaldırır, mevcut hook'lara dokunmaz. Varsayılan kapsam V-05'teki gibi.
  - Kurulum sonrası kullanıcıya ne yapması gerektiğini söyler (Codex için `/hooks` ile güven).
  - `--decide` bayrağı tanınır ama bu görevde karar beklemez: olayı gönderir, çıktı vermeden çıkar (köprü 6a'da).
- **Kabul:**
  - Collector kapalıyken `kulectl hook` 50 ms altında, 0 koduyla ve boş stdout ile biter; olay spool'a düşmüştür.
  - Bozuk JSON, boş stdin, yazılamayan spool dizini: hepsinde 0 kodu ve boş stdout.
  - `install-hooks` iki kez çalıştırıldığında girdiler yinelenmez; `uninstall-hooks` dosyayı kurulum öncesi haline getirir (kullanıcının kendi hook'ları dahil).
  - Ortam değişkeninin hook'a ulaşıp ulaşmadığı gerçek oturumla sınanmış, sonuç `docs/05` bölüm 5'e yazılmıştır.
- **Doğrula:** `go test ./cmd/kulectl/... && echo '{}' | go run ./cmd/kulectl hook claude; test $? -eq 0`
- **Not:** `kulectl hook` uygulama kapalıyken ortanca 6 ms. Hook komutu `PATH`'e değil `~/.kule/bin/kulectl` bağlantısına bakar. Ayar dosyası işlemleri `internal/hooks` içinde (7b de kullanacak). Uygulama açıkken 300 ms'yi aşan olay spool'a düşer, 3e onu düzenli boşaltır.

### 3e · Olay hattı
- **Durum:** bitti
- **Bağlı:** 3a, 3b, 3c, 1d
- **Dal:** `task/3e-pipeline`
- **Oku:** `docs/04-durum-makinesi.md` (oturum ile görevi eşleme, yeniden oynatma), `docs/02-mimari.md` (genel resim)
- **Yap:**
  - Collector işleyicisi: ham olay → adaptör `Normalize` → oturum bul/oluştur → görev eşle (dört adımlı kural) → `state.Reduce` → durum ve olayı tek işlemde yaz → etkileri yayınla.
  - Etki yürütücüsü: `UnblockDependents` (bağlı görevlerin bağımlılıkları bittiyse `deps_satisfied` üret), `Notify` (şimdilik kanala yaz; 4b tüketecek), `RunVerify` ve `Launch` (şimdilik loglar; faz 5).
  - `internal/app` içinde collector'ı uygulama açılışında başlat, kapanışta düzgün durdur.
  - `kulectl replay`: `events` tablosunu baştan oynatıp `tasks.status` ile karşılaştırır, farkları basar.
  - Eşlenmeyen oturumlar snapshot'ta ayrı bir alanda görünür (gerekirse `PlanSnapshot`'a `unmatchedSessions` ekle; Go, TS ve örnek veriyi birlikte güncelle).
- **Kabul:**
  - Uçtan uca test: collector'a `testdata/hooks/claude/` yükleri sırayla POST edilir; görev `ready → running → waiting → running → ...` geçişlerini yapar ve snapshot değişir.
  - Aynı olay iki kez gelirse (spool + canlı) durum bozulmaz.
  - `kulectl replay` temiz veritabanında fark bulmaz.
- **Doğrula:** `go test -race ./internal/... && go run ./cmd/kulectl replay --help`
- **Not:** Yeniden oturum açan eski oturumun gecikmiş kapanışı yok sayılır. Port doluysa uygulama açık kalır, olaylar spool'dan 2 sn'de bir alınır. Eşlenmeyen oturumlardan yalnızca projenin dizinindekiler gösterilir. `UnmatchedSessions` alanı 1d'de zaten vardı.

### 3f · Uçtan uca deneme
- **Durum:** bitti
- **Bağlı:** 3d, 3e, 2d
- **Dal:** `task/3f-e2e`
- **Oku:** `docs/01-urun.md` (kullanım akışı, başarı ölçütü), `docs/05-agent-entegrasyonu.md` (bölüm 5)
- **Yap:**
  - `testdata/demo/` altında küçük bir deneme deposu ve üç görevlik `kule.yaml` hazırla.
  - Gerçek Claude Code ve gerçek Codex oturumuyla senaryoyu yürüt: hook'ları kur, `kulectl run 1a`, izin isteği oluştur, turu bitir, kontrolü elle çalıştır, bitti say, sıradaki görevin açıldığını gör.
  - Bulduğun her uyumsuzluğu düzelt ya da ilgili göreve **Not** olarak yaz.
  - `docs/05` bölüm 5'teki listeyi güncelle: sınananları işaretle, sonuçları yaz.
  - `README.md` içine "sürüm 1 nasıl kullanılır" bölümü ekle (kurulum, hook bağlama, `kulectl run`).
- **Kabul:**
  - Senaryo iki agent'la da baştan sona çalışır; her adımda pencere doğru durumu gösterir.
  - Uygulama kapalıyken yapılan bir tur, uygulama açıldığında doğru duruma yansır.
  - `docs/05` bölüm 5'te sınanmamış madde kalmışsa nedeni yazılıdır.
- **Doğrula:** `go test ./... && (cd frontend && npm test -- --run) && task build`
- **Not:** Claude Code: gerçek `claude -p` (haiku) ile `testdata/demo` kopyasında izin isteği, tur sonu, uygulama kapalıyken tur ve bitti say denendi; etkileşimli oturum klasör güveni istediği için denenmedi. Codex: gerçek 0.180.0 ikilisi, etkileşimli oturum, sahte yerel model (bu makinedeki giriş geçersiz). Pencere, aynı arka ucun sunucu derlemesiyle tarayıcıda izlendi.
