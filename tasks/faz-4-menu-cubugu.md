# Faz 4 · menü çubuğu ve bildirim

Amaç: pencere kapalıyken de "sıra bende mi" sorusunun cevabı. Bu faz bittiğinde sürüm 1 tamamdır.

Karşılaştırma görüntüsü: `design/menu-cubugu.png`. Kaynak: `design/kaynak/menu-cubugu.dc.html`.

### 4a · Menü çubuğu ikonu ve penceresi
- **Durum:** bitti
- **Bağlı:** 2d
- **Dal:** `task/4a-menubar`
- **Oku:** `docs/06-arayuz.md` (menü çubuğu), Wails v3 sistem tepsisi dokümanı
- **Yap:**
  - Menü çubuğu ikonu (şablon ikon; açık ve koyu menü çubuğunda okunur) ve yanında "sıra sende" sayısı.
  - İkona bağlı çerçevesiz pencere: `screens/MenuBarWindow`, 380px genişlik, içerik yüksekliğine göre boy.
  - İçerik `docs/06`'daki beş bölüm. Aynı store ve aynı snapshot kullanılır; ikinci bir veri yolu açma.
  - En eski bekleyen görev açılmış halde ve düğmeleriyle; düğmeler ana penceredeki eylemlerle aynı yoldan gider.
  - `pencereyi aç`: ana pencereyi öne getirir. Bir satıra tıklamak ana pencereyi açıp o görevi seçer.
  - Ana pencere kapatıldığında uygulama çıkmaz, menü çubuğunda yaşamaya devam eder. Çıkış ikonun sağ tık menüsünde.
- **Kabul:**
  - Görüntüyle yan yana konduğunda yerleşim ve renkler aynı.
  - Sayı snapshot ile aynı anda güncellenir; 0 olduğunda yalnızca ikon kalır.
  - Pencere dışına tıklayınca kapanır; `esc` kapatır.
- **Doğrula:** `(cd frontend && npm test -- --run && npm run build) && task build`
- **Not:** Pencere kapatma, tepsiye tıklama, boy değişimi, sayı ve Dock'tan geri açma paketlenmiş uygulamada programla sınandı; dışına tıklama ve `esc` Wails'in `HideOnFocusLost`/`HideOnEscape` ayarına bırakıldı, elle denenmedi. İkonlar `build/icon/draw.swift` ile üretilir.

### 4b · Bildirimler
- **Durum:** bitti
- **Bağlı:** 3e
- **Dal:** `task/4b-notifications`
- **Oku:** `docs/06-arayuz.md` (bildirimler), Wails v3 bildirim servisi dokümanı
- **Yap:**
  - 3e'deki `Notify` etkisini tüket: `docs/06` tablosundaki başlık ve metinle sistem bildirimi gönder.
  - Aynı görev için 60 sn içinde ikinci bildirimi bastır.
  - Bildirime tıklamak pencereyi açar ve görevi seçer.
  - İlk kullanımda bildirim izni iste; reddedilirse sessizce devam et ve ayarlarda durumu göster.
  - `config.yaml`: `notifications: all | attention_only | off`.
- **Kabul:**
  - Dört bildirim türünün metni için test vardır (uzun mesajın 120 karakterde kesilmesi dahil).
  - Bastırma kuralı sahte saatle test edilmiştir.
  - Plan duraklatılmışken de bildirim gelir (duraklatma yalnızca başlatmayı durdurur).
- **Doğrula:** `go test ./internal/app/... ./internal/...`
- **Not:** Metin ve bastırma kuralı `internal/engine/notice.go` içinde, sahte saatle test edildi. Bildirim servisi paketlenmiş uygulamada hatasız açılıyor; sistem izin sorusu ve bildirime tıklama elle denenmedi (izin kullanıcıya ait).

### 4c · Sessizlik tespiti
- **Durum:** bitti
- **Bağlı:** 3e, 4a
- **Dal:** `task/4c-stale`
- **Oku:** `docs/04-durum-makinesi.md` (`stale` bayrağı), `docs/06-arayuz.md` (durum gösterimi)
- **Yap:**
  - Zamanlayıcı (30 sn'de bir): `running` görevlerde son olaydan bu yana `stale_after` geçtiyse snapshot'ta `stale: true`.
  - Arayüzde: halka `--dim`, metnin sonunda `· {n} dk sessiz`.
  - Bir görev sessizleştiğinde tek seferlik bildirim: `{kimlik} {n} dakikadır sessiz`.
  - `stale_after` ayarı `config.yaml` içinde (varsayılan 10 dk).
  - Süre metinleri (`3 dk`, `1 sa 12 dk`, saat `13:20`) için tek bir biçimlendirici; arayüz her 30 sn'de bir süreleri yeniler.
- **Kabul:**
  - Yeni bir olay geldiğinde bayrak hemen kalkar.
  - `waiting`, `review`, `failed` görevler sessiz sayılmaz (zaten senden bekliyorlar).
  - Biçimlendirici sınır değerleriyle test edilmiştir (59 sn, 60 sn, 59 dk, 60 dk, dünden kalan).
- **Doğrula:** `go test ./internal/... && (cd frontend && npm test -- --run)`
- **Not:** Zamanlayıcı ve tek seferlik bildirim 4b ile aynı commit'te (`checkSilence`); bayrak, halka rengi ve süre biçimlendirici 1d ve 2b'de yapılmıştı, sınır değerleri `lib/time.test.ts` içinde. Açılışta zaten sessiz olan görevler için bildirim gitmez.
