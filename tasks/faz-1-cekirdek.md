# Faz 1 · çekirdek

Amaç: arayüz ve agent olmadan test edilebilen iş mantığı. 1a, 1b ve 1c birbirinden bağımsızdır, aynı anda yapılabilir.

### 1a · Plan okuyucu ve doğrulayıcı
- **Durum:** bitti
- **Bağlı:** 0b
- **Dal:** `task/1a-plan-parser`
- **Oku:** `docs/03-veri-modeli.md` (bölüm 1)
- **Yap:**
  - `internal/plan`: `kule.yaml` dosyasını okuyan `Load(path) (*Plan, error)`.
  - Varsayılanları uygula: `defaults.agent`, `defaults.verify`, faz içi varsayılan bağımlılık (önceki görev), `needs` yazılmışsa varsayılanı ez.
  - Doğrulama: yinelenen kimlik, tanımsız referans, döngü, bilinmeyen agent, eksik `prompt`. Her hata dosya satırını taşır (`yaml.Node` kullan).
  - `TopoOrder()` ve `Dependents(key)` yardımcıları.
  - `kulectl plan validate [yol]`: hataları basar, hata varsa 1 ile çıkar; yoksa görev sayısını ve en uzun zinciri yazar.
- **Kabul:**
  - `docs/03` içindeki örnek plan hatasız yüklenir.
  - Hata tablosundaki beş hata türünün her biri için bir test verisi ve beklenen mesaj vardır.
  - `needs: []` "bağımlılık yok" olarak yorumlanır; `needs` hiç yazılmamışsa varsayılan uygulanır. İkisi ayrı test edilir.
  - Tırnaksız yazılmış `1`, `0b`, `1e3` gibi kimlikler metin olarak okunur (test edilir).
- **Doğrula:** `go test ./internal/plan/... && go run ./cmd/kulectl plan validate testdata/plans/ornek.yaml`
- **Not:** Kimliklerde yol karakterleri (`/`, `..`) reddedilir: kimlik dizin, dal ve oturum adına dönüşüyor. En uzun zincir için `LongestChain()` eklendi.

### 1b · Veritabanı katmanı
- **Durum:** bitti
- **Bağlı:** 0b
- **Dal:** `task/1b-store`
- **Oku:** `docs/03-veri-modeli.md` (bölüm 2), `docs/02-mimari.md` (yerel dosyalar)
- **Yap:**
  - `internal/store`: SQLite açılışı (WAL, `foreign_keys=on`, `busy_timeout`), gömülü SQL dosyalarından ileri yönlü göç.
  - `docs/03` içindeki şemanın tamamı ilk göç olarak.
  - Depo işlevleri: proje/plan/görev ekle-oku, `AppendEvent`, `UpdateTaskState`, oturum ekle/bul (`agent` + `agent_session`), izin isteği ekle/karara bağla, kontrol çalışması ekle/bitir.
  - Bir olayın eklenmesi ile görev durumunun güncellenmesi tek işlemde (transaction) yapılır.
  - Veri dizini `~/.kule/`; testlerde geçici dizin. Dizin `0700`, dosyalar `0600`.
- **Kabul:**
  - Boş veritabanında göç çalışır; ikinci açılışta tekrar çalışmaz.
  - `events` tablosunda güncelleme ya da silme yapan bir işlev yoktur.
  - İki bağlantı aynı anda yazıp okuyabilir (eşzamanlılık testi).
- **Doğrula:** `go test -race ./internal/store/...`
- **Not:** `~/.kule` yolları ve `config.yaml` için `internal/config` eklendi. Test ve deneme için veri dizini `KULE_HOME` ile değiştirilebilir. `events` tablosu tetikleyiciyle de korunur.

### 1c · Durum makinesi
- **Durum:** bitti
- **Bağlı:** 0b
- **Dal:** `task/1c-state-machine`
- **Oku:** `docs/04-durum-makinesi.md` (tamamı)
- **Yap:**
  - `internal/state`: `Event`, `TaskState`, `Effect` tipleri ve `Reduce(task, ev, now) (TaskState, []Effect)`.
  - Geçiş tablosunu veriyle tanımla (kod içinde `switch` yığını yerine tablo); testler aynı tablodan üretilir.
  - `IsAttention(status)`, `HoldsSlot(status)`, `IsStale(task, now, after)` yardımcıları.
  - Paket dosya, ağ ve saat erişimi içermez; zaman parametreyle gelir.
- **Kabul:**
  - `docs/04` içindeki geçiş tablosunun her satırı için bir test durumu vardır.
  - Tabloda olmayan (durum, olay) çiftleri durumu değiştirmez ve etki üretmez; bunun için özellik testi (tüm çiftleri dolaşan) vardır.
  - Yeniden oynatma testi: bir olay dizisi baştan `Reduce` edildiğinde beklenen son durum çıkar.
  - `turn_completed`, aynı turda `done_reported` gelmişse `waiting` üretmez.
- **Doğrula:** `go test ./internal/state/...`
- **Not:** Tabloya eklenen satırlar K-11 altında; `stopped` / `launch_failed` nedenleri zamanlayıcının görevi hemen yeniden açmasını engeller.

### 1d · Plan yükleme ve snapshot üretici
- **Durum:** bitti
- **Bağlı:** 1a, 1b, 1c
- **Dal:** `task/1d-snapshot`
- **Oku:** `docs/03-veri-modeli.md` (bölüm 2 notları, bölüm 3), `docs/06-arayuz.md` (sıra sende cümleleri ve düğme tabloları)
- **Yap:**
  - `store.SyncPlan(project, plan)`: `kule.yaml` içeriğini veritabanına işler. Görevler `key` ile eşlenir; mevcut durum korunur, yeniler eklenir, silinenler `removed` işaretlenir. Bağımlılığı olmayan yeni görevler `ready`, diğerleri `blocked` başlar.
  - `internal/snapshot.Build(store, planID, now) (PlanSnapshot, error)`.
  - `attention` alanı: cümle ve birincil/ikincil eylem, `docs/06` içindeki tablodan üretilir. Cümleler arka uçta değil arayüzde çevrilecekse cümle yerine anahtar + parametre gönder ve `docs/03`'ü güncelle; hangisini seçtiğini **Not**'a yaz.
  - `waitingFor`: `blocked` görevin bitmemiş ilk bağımlılığı.
  - `kulectl status`: snapshot'ı terminalde tablo olarak basar.
- **Kabul:**
  - Örnek plan yüklenip tasarımdaki durumu üreten olaylar eklendiğinde `Build` çıktısı `testdata/snapshot.json` ile aynıdır (zaman alanları dışında).
  - Plan dosyası değişip yeniden yüklendiğinde biten görevler bitmiş kalır.
- **Doğrula:** `go test ./internal/snapshot/... ./internal/store/... && go run ./cmd/kulectl status --help`
- **Not:** Cümle yerine tür + ayrıntı gönderiliyor (K-10); cümleyi arayüz kurar. Köprü isteği tutmuyorsa izin görevi `permission_terminal` türüyle gelir (düğmeler: terminale git / durdur).
