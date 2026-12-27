# Faz 2 · arayüz

Amaç: tasarımın birebir uygulanması. 2a–2c arka uç olmadan, `testdata/snapshot.json` ile yapılır; çekirdek fazıyla paralel yürür.

Her görevde ekran görüntüsüyle karşılaştır: `design/ana-pencere.png`. Ölçü ya da renkten emin değilsen `design/kaynak/ana-pencere.dc.html` içindeki satır içi stile bak.

### 2a · Token'lar ve temel bileşenler
- **Durum:** bitti
- **Bağlı:** 0b
- **Dal:** `task/2a-primitives`
- **Oku:** `docs/06-arayuz.md` (yön, token'lar, durum gösterimi, panel)
- **Yap:**
  - `frontend/src/styles/tokens.css` ve temel stil: `@font-face` (yerel dosyalar), gövde, odak halkası, `kbd`.
  - Bileşenler: `Pane` (başlık kenarlıkta, isteğe bağlı sağ başlık), `Marker` (durum → şekil/renk, yanıp sönme), `StatusText`, `Button` (birincil / ikincil / sessiz; sağda kısayol ipucu), `Kbd`, `Switch`, `Stepper`, `ProgressBar`, `Segments`.
  - `frontend/src/i18n/tr.ts`: anahtar yapısı ve `t()` yardımcısı; durum metinleri burada.
  - `/#/gallery` adresinde tüm bileşenleri ve tüm durumları yan yana gösteren bir galeri sayfası.
- **Kabul:**
  - `Marker` on durumun hepsini `docs/06` tablosundaki gibi çizer; kare/daire kuralı doğru.
  - `prefers-reduced-motion` altında yanıp sönme yok.
  - Bileşenlerde sabit renk kodu yok, yalnızca token.
  - Tüm düğmeler klavyeyle odaklanır ve odak halkası görünür.
- **Doğrula:** `cd frontend && npm test -- --run && npm run build`
- **Not:** `Button` dört görünüm taşır: `primary`, `plain`, `outline` (sıra sende satırı), `quiet`.

### 2b · Ana pencere, örnek veriyle
- **Durum:** bitti
- **Bağlı:** 2a
- **Dal:** `task/2b-main-static`
- **Oku:** `docs/06-arayuz.md` (ana pencere, alt çubuk, daralma)
- **Yap:**
  - `screens/MainWindow`: beş bölge. Veri `testdata/snapshot.json` dosyasından gelir.
  - Bileşenler: `TopBar`, `PlanPane`, `AttentionPane` + `AttentionRow`, `BoardPane` + `PhaseRow` + `TaskCard` + bağlantı çizgisi, `AgentsPane`, `TaskDetailPane`, `StatusBar`.
  - Sütun sayısı en uzun fazdan hesaplanır; 3'ten uzun fazda panel yatay kayar.
  - Bu görevde etkileşim yok: seçili görev sabit (`2b`), düğmeler tıklanır ama bir şey yapmaz.
- **Kabul:**
  - 1360×1020 pencerede ekran görüntüsüyle yan yana konduğunda yerleşim, renk ve metinler aynı.
  - 1100px ve 760px genişliklerde `docs/06`'daki daralma kuralları çalışır; hiçbir metin taşmaz ya da kesilmez (başlıktaki `…` dışında).
  - Her kart türü (olağan, seçili, kesikli) ve her bağlantı türü (düz, kesikli) doğru çizilir.
- **Doğrula:** `cd frontend && npm test -- --run && npm run build`
- **Not:** Ana pencere 1360, 1100 ve 760 genişliklerinde tarayıcıda `design/ana-pencere.png` ile karşılaştırıldı. Farklar: sıra sende listesi en eskiden başlar (K-09), izin görevinde `terminalde sor` düğmesi var. 1100px'te kart sütunları 202px'in altına inmez, panel yatay kayar; yoksa durum metni kesiliyordu. 2c ile birlikte yazıldı.

### 2c · Etkileşim ve klavye
- **Durum:** bitti
- **Bağlı:** 2b
- **Dal:** `task/2c-interaction`
- **Oku:** `docs/06-arayuz.md` (klavye, seçili görev paneli düğme tablosu, kenar durumları)
- **Yap:**
  - `store.ts`: snapshot ve seçili görev kimliği için tek durum kaynağı. Eylemler şimdilik bir `actions` arayüzüne gider; sahte uygulaması konsola yazar.
  - Seçim: karta, sıra sende satırına ya da agent'lar panelindeki satıra tıklamak aynı görevi seçer; üçü de seçili hali gösterir.
  - Klavye: `docs/06` tablosundaki tüm kısayollar. Girdi odaktayken devre dışı.
  - Arama: kimlik, başlık, agent ve dal üzerinde süzer; eşleşmeyen kartlar soluklaşır.
  - Plan kontrolleri (sayaç, anahtar, duraklat) yerel durumda çalışır.
  - `blocked` görevde `şimdi başlat` onay satırı.
  - Kenar durumları için ekranlar: proje yok, plan hatalı, plan başlamadı, hepsi bitti. Galeriye ekle.
  - `?` ile açılan kısayol listesi.
- **Kabul:**
  - Fare kullanmadan her göreve gidilip birincil eylemi tetiklenebilir.
  - Seçili görev değiştiğinde sağ paneldeki düğmeler `docs/06` tablosuna göre değişir (her durum için test).
  - Snapshot yenilendiğinde seçim korunur; seçili görev plandan silinmişse ilk sıra sende görevine geçer.
- **Doğrula:** `cd frontend && npm test -- --run && npm run build`
- **Not:** Etkileşim kodu 2b ile aynı commit'te, testleri burada. Bitmiş planda duraklat düğmesi gizli. Araması olan alan ve düğme odağı kısayolları yutar; boşluk odaktaki düğmeyi çalıştırır.

### 2d · Canlı veri
- **Durum:** bitti
- **Bağlı:** 2c, 1d
- **Dal:** `task/2d-live-data`
- **Oku:** `docs/03-veri-modeli.md` (bölüm 3, arayüze açılan metotlar), `docs/02-mimari.md` (app paketi)
- **Yap:**
  - `internal/app`: Wails servisi. `GetSnapshot`, `Act`, `SetMaxParallel`, `SetAutoAdvance`, `SetRunState`, `GetTaskEvents`. Bu görevde `Act` yalnızca `markDone` ve `runVerify` dışındakiler için "henüz yok" hatası döner; ayar metotları veritabanına yazar.
  - Snapshot değiştiğinde `snapshot:changed` olayı yayınlanır. Değişiklik bildirimi için store'a basit bir abone mekanizması ekle.
  - Arayüzde sahte `actions` yerine Wails bağlamaları; örnek veri yalnızca galeri ve testlerde kalır.
  - Uygulama açılışında son açık proje yüklenir; proje yoksa "proje yok" ekranı. Geçici olarak proje yolu `~/.kule/config.yaml` içinden okunur (proje ekleme ekranı 7a'da).
  - Hata gösterimi: başarısız eylem alt çubukta tek satır hata olarak görünür, 6 sn sonra kaybolur.
- **Kabul:**
  - Uygulama içinden store'a bir olay eklendiğinde arayüze `snapshot:changed` gider (entegrasyon testi). Gerçek hook akışı 3f'de sınanır.
  - Uygulama kapatılıp açıldığında aynı durum görünür.
  - Arayüz arka uçtan `PlanSnapshot` dışında veri şekli almaz (`GetTaskEvents` hariç).
- **Doğrula:** `go test ./internal/app/... && (cd frontend && npm test -- --run && npm run build) && task build`
- **Not:** Geçici `config.yaml` proje yolu yazılmadı; proje ekleme (klasör seçici ve veritabanı) doğrudan burada yapıldı, menüsü 7a'da. Bağlamalar üretilmiyor, arayüz metotları adla çağırıyor. `-tags server` derlemesiyle tarayıcıda denendi: ayarlar kalıcı, başarısız eylem alt çubukta görünüyor.
