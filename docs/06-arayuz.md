# 06 · Arayüz

Tasarımın doğrusu ekran görüntüleridir: `design/ana-pencere.png` (1360×1020) ve `design/menu-cubugu.png` (380×540). Bu doküman onları ölçülere ve davranışa çevirir. Görüntü ile doküman çelişirse görüntü kazanır; farkı `docs/07-kararlar.md` içine yaz. Yazı boyutu, köşe ve düğme yüksekliğinde bu doküman geçerlidir (K-35).

## Yön

"Terminal ruhu, yumuşak hali." Bir TUI gibi tek monospace yazı tipi ve iki boyut (ad ve düğme 13px, açıklama 12px); ama köşeler yuvarlak, renkler pastel, boşluk bol. Kullanıcı terminal bilmek zorunda değildir: her durumun düz bir cümlesi ve tıklanacak bir düğmesi vardır.

Yapma: gradyan, gölge, cam efekti, emoji, ikon paketi, büyük harfli başlık, ikinci bir yazı ailesi.

## Token'lar

`frontend/src/styles/tokens.css`:

```css
:root {
  /* zemin */
  --bg:            #1C1B22;
  --surface:       #26252F;   /* kart, düğme, girdi */
  --surface-sel:   #2C2B36;   /* seçili satır */
  --border:        #3D3B4A;   /* panel kenarlığı */
  --border-dashed: #4A4759;   /* sıradaki kart */
  --rail:          #6B677C;   /* biten bağlantı, boş halka */
  --rail-dash:     #5E5A70;   /* açılmamış bağlantı */

  /* metin */
  --text:          #E4E1EE;
  --dim:           #A19DB3;

  /* vurgu ve durum */
  --accent:        #FFB38A;   /* şeftali: sıra sende, birincil düğme, odak */
  --on-accent:     #2A1A10;
  --ok:            #8FE0B0;   /* nane: bitti */
  --run:           #8CC4FF;   /* gök: çalışıyor */
  --review:        #C7ADFF;   /* lila: kontrol sende */
  --fail:          #FF8FA3;   /* gül: kontrol kaldı */

  /* yazı */
  --font: 'JetBrains Mono', ui-monospace, monospace;
  --fs:        13px;          /* ad, durum, düğme */
  --lh:        1.5;
  --fs-title:  14px;          /* seçili görev başlığı */
  --fs-id:     20px;          /* seçili görev kimliği */
  --fs-small:  12px;          /* ikinci satır, süre, not, alan listesi, komut, sağ başlık, alt satır */

  /* köşe */
  --r-pane:   10px;
  --r-ctl:     8px;           /* düğme, kart, girdi */
  --r-row:     6px;
  --r-kbd:     4px;
  --r-mark:    3px;           /* kare işaret */

  /* boşluk */
  --pad-window: 14px 16px;
  --gap-pane:   20px;         /* paneller arası; kenarlıktaki başlığa yer bırakır */
  --gap-col:    16px;

  /* yükseklik */
  --h-ctl: 30px;              /* düğme, girdi, anahtar, oturum satırı */
  --h-row: 28px;              /* sağ sütundaki satırlar */
}
```

Kalınlıklar: 400 (gövde), 500 (panel ve faz başlığı), 700 (görev kimliği, birincil düğme, "kule").

Yazı tipi dosyaları `frontend/public/fonts/` altında paketlenir (JetBrains Mono, OFL lisansı). Çalışma anında ağdan yükleme yapılmaz.

## Durum gösterimi

Her durum üç şeyle birlikte gösterilir: şekil, renk, metin.

| Durum | İşaret (10×10) | Renk | Metin |
|---|---|---|---|
| `done` | dolu daire | `--ok` | bitti |
| `running` | 3px halka, yavaş yanıp sönen | `--run` | çalışıyor |
| `verifying` | 3px halka, yanıp sönen | `--run` | kontrol ediliyor |
| `waiting` (permission) | dolu yuvarlak köşeli kare | `--accent` | izin bekliyor |
| `waiting` (turn_ended, session_closed, no_signal) | dolu yuvarlak köşeli kare | `--accent` | cevap bekliyor |
| `review` | dolu yuvarlak köşeli kare | `--review` | kontrol sende |
| `failed` | dolu yuvarlak köşeli kare | `--fail` | kontrol kaldı |
| `ready` | 2px halka | `--text` | hazır |
| `queued` | 2px halka | `--dim` | yuva bekliyor |
| `blocked` | 2px halka | `--rail` | sırada |

Kural: **kare = senden bir şey bekleniyor**, **daire = beklenmiyor**.

Yanıp sönme: opaklık 1 ↔ 0.3, 0.9 sn, `ease-in-out`, `alternate`. `prefers-reduced-motion: reduce` altında animasyon yok.

`stale` görevde metnin sonuna `· 12 dk sessiz` eklenir ve halka `--dim` olur.

## Panel

Her bölüm bir paneldir: 1px `--border`, `--r-pane`, başlık kenarlığın üstünde oturur.

```
╭─ sıra sende 3 ──────────────────────╮
│                                     │
╰─────────────────────────────────────╯
```

Uygulaması: panelin ilk çocuğu `margin-top: -10px` alan bir satır; başlığın arka planı `--bg`, yatay dolgusu 8px. Sağ başlık (ör. "şu an 2/3 agent çalışıyor") aynı satırın sağ ucunda, aynı teknikle durur. Panel iç dolgusu `0 8px 8px`.

## Ana pencere

Üst satırdaki iki düğme ekranı seçer (`aria-current`):

- **oturumlar:** sıra sende, süren işler, eski oturumlar; sağda izinler ve seçili oturum. Plan gerektirmez: `kule.yaml` olmayan projede de çalışır, plan hatası burada gösterilmez.
- **görev planı:** plan paneli, sıra sende, görev planı; sağda agent'lar, izinler, seçili görev.

Kullanıcı seçmediyse plan başlamışsa plan, değilse oturumlar açılır. Bir görevi seçmek plan ekranına, bir oturumu seçmek oturumlar ekranına geçirir. `boşluk` yalnızca plan ekranında çalışır: görünmeyen plan başlatılamaz. Oturumlar ekranında `j`/`k` süren oturumlarda gezer, alt satır oturumları sayar. Menü çubuğu penceresi plan başlamadıysa plandan söz etmez.

Aşağıdaki bölgeler iki ekranın parçalarıdır:

### 1. Üst satır

`kule` (700, `--accent`) · `/` · proje adı (düğme: proje listesi, `proje ekle`, `{proje} projesini kaldır`; `esc` ya da dışarı tıklama kapatır) · arama girdisi (`/  görev, agent veya dal ara`, `--surface`, `--r-ctl`, yükseklik `--h-ctl`) · sağda bağlantı göstergesi (8px daire + "bağlantı açık" / "bağlantı yok").

### 2. Plan paneli

Soldan sağa: plan adı (700) · ilerleme çubuğu (150×8, `--border` üstünde `--ok`) + "2/9 görev bitti" · plan durumu (nokta + "çalışıyor" `--run` / "duraklatıldı" `--accent` / "başlamadı" `--dim`).

Sağda kontroller:

| Kontrol | Davranış |
|---|---|
| `aynı anda [-] 3 [+] agent` | `max_parallel`, 1–8 arası. Düğmeler 36×36. |
| anahtar: `sıradakini otomatik başlat` | `auto_advance`. `role="switch"`. Açıkken ray `--ok`. |
| anahtar: `hepsini otomatik onayla` | Projenin izin kuralı `all` ise açık (bkz. izinler paneli). |
| `duraklat` / `devam et` | Plan durumu. Plan başlamadıysa etiket `planı başlat` ve düğme birincil stilde. |
| `planı düzenle` | Sürüm 1'de `kule.yaml` dosyasını varsayılan düzenleyicide açar. |

### 3. Sıra sende paneli

Başlık `--accent` renginde, yanında sayı. Her satır:

- işaret · kimlik (700) · iki satır metin: görev başlığı, altında `--dim` renkte durum cümlesi
- sağda iki düğme: birincil (`--accent` zemin, `--on-accent` metin, 700) ve ikincil (`--surface`, 1px `--border`)

Satırın metin kısmına tıklamak görevi seçer; düğmeler eylemi doğrudan yapar. Seçili satırın zemini `--surface-sel`.

Cümle ve düğmeler:

| Durum | Cümle | Birincil | İkincil |
|---|---|---|---|
| `waiting` / permission | `{agent} izin istiyor: {komut}` | izin ver | reddet |
| `waiting` / no_signal | `{agent} açıldı ama haber vermedi. terminalde bir soru bekliyor olabilir` | terminale git | durdur |
| `waiting` / turn_ended | `{agent} durdu, cevabını bekliyor` | terminale git | bitti say |
| `waiting` / session_closed | `{agent} oturumu kapandı` | yeniden başlat | bitti say |
| `review` | `{agent} işi bitirdi, kontrol etmeni bekliyor` | kontrolü çalıştır | diff'i aç |
| `failed` | `{agent} bitirdi ama {özet}` | tekrar dene | logu aç |

Sıralama: en uzun süredir bekleyen en üstte. Panel boşsa tek satır: `şu an senden beklenen bir şey yok.`

### 4. Görev planı paneli

Sağ başlık: `şu an {aktif}/{sınır} agent çalışıyor`.

Izgara: ilk sütun 150px (faz adı + ilerleme parçaları + `1/3`), sonra eşit genişlikte adım sütunları. Sütun sayısı en uzun fazın görev sayısıdır; başlık satırı `1. adım`, `2. adım` ...

- **Satır = faz (iş kolu).** Satırlar birbirine paralel ilerler.
- **Sütun = faz içi sıra.** Soldan sağa, önceki bitince başlar.
- Görevi yapan agent kartın alt satırında yazar; aynı satırdaki görevler farklı agent'larda olabilir.

Kart (`--surface`, `--r-ctl`, dolgu `7px 10px`):

```
● 1a                    bitti
User şeması ve migration
claude code · 13:20
```

- 1. satır: işaret · kimlik (700) · sağda durum metni (durum renginde)
- 2. satır: başlık, taşarsa `…`
- 3. satır (`--dim`): `{agent} · {süre ya da saat}`; `blocked` ise `{kimlik} bitince başlar`

Kart türleri:

| Tür | Görünüm |
|---|---|
| olağan | `--surface` zemin, kenarlık yok |
| seçili | 1px `--accent` kenarlık |
| `blocked`, `ready`, `queued` | zemin yok, 1px kesikli `--border-dashed` |

Kartlar arası bağlantı: 14px genişlikte 2px çizgi. Önceki görev bittiyse düz `--rail`, değilse kesikli `--rail-dash`.

Panelin altında açıklama (`--dim`): `satırlar aynı anda ilerler. satırın içinde görevler soldan sağa, önceki bitince başlar. görevi hangi agent'ın yaptığı kartın altında yazar.`

Faz 3'ten uzun planlar: sütunlar 220px'in altına inmez, panel yatay kayar.

**Süren işler paneli** görev planının üstünde, **eski oturumlar paneli** altındadır. Kule'nin açmadığı oturumlar yalnızca buralarda görünür, plan görevleriyle karışmaz.

- **Satır:** işaret · ad (500) · durum · son hareketten beri geçen süre. İkinci satır (`--dim`): adım parçaları ve `{biten}/{hepsi}`, çalışıyorsa şu anki adım, değilse son mesaj. Not varsa üçüncü satır (`--accent`): `not: {not}`.
- **Süren:** çalışan, izin bekleyen cevabını bekleyen ya da son 12 saatte hareket eden oturum. `eskilere kaldır` ve `süren işlere al` bunu değiştirir; eskilere kaldırılan oturum yeniden çalışınca geri gelir.
- **Eski:** kapalı durur, `hepsini göster` ile açılır. Arama eşleşenleri kendiliğinden gösterir.
- Seni bekleyen oturum yalnızca sıra sende panelindedir, burada tekrarlanmaz. Sıra: çalışan, beklemede olan, biten; kendi içinde en son hareket eden üstte. Sağ başlık bunların sayısıdır (`1 çalışıyor · 3 beklemede · 4 bitti`), sıfır olan yazılmaz. Durum ve süre sabit genişlikte sütunlardır; adım çubuğu yalnızca adımlar bitmemişken görünür.
- Duran oturumun durumu son turundan okunur (`docs/05`): `cevap bekliyor`, `beklemede`, `bitti`; okunamazsa `boşta`. İkinci satırda bu sonucun okunduğu cümle yazar.
- Claude'da arşivlenen gizlenir. Claude'un listesinde olmayan oturum 24 saat ses çıkmazsa gizlenir. İzin bekleyen oturum ayrıca sıra sende panelinde çıkar: isteğin tamamı, `izin ver`, `reddet`, `claude'da aç`. Son turu soruyla biten oturum da buradadır: sorunun kendisi, `claude'da aç`, `eskilere kaldır`. Kule'nin tutamadığı soruda (süresi dolmuş istek, `AskUserQuestion`) yalnızca `claude'da aç` kalır.

### 5. Sağ sütun (360px)

**agent'lar paneli:** her agent için ad (500) + `{n} açık oturum`, altında o agent'ın bitmemiş ve başlamış görevleri: işaret · kimlik · başlık · durum metni. Satır `--h-row`, tıklayınca görev seçilir.

**Seçili görev paneli:** başlığı `faz {n} · {faz adı}`.

- kimlik (`--fs-id`, 500) + durum hapı (`--surface` zemin, tam yuvarlak, işaret + metin)
- başlık (`--fs-title`, 500)
- alan listesi (etiket sütunu 72px, `--dim`): `agent`, `dal`, `son olay`
- `bitince çalışacak kontrol`: `$ {komut}` kutusu (`--surface`, `--r-ctl`), altında son sonuç (`geçti · 13:20`, `kaldı · 2 test kırık · 13:46`, `henüz çalıştırılmadı`)
- `agent'ın son mesajı`: düz paragraf; mesaj yoksa bölüm çizilmez
- en altta iki düğme, dikey: birincil (sağında `enter`) ve ikincil (sağında `t`)

Duruma göre düğmeler:

| Durum | Birincil | İkincil |
|---|---|---|
| `waiting` / permission | izin ver | reddet |
| `waiting` / diğer | terminale git | bitti say |
| `running`, `verifying` | terminale git | durdur |
| `review` | kontrolü çalıştır | diff'i aç |
| `failed` | tekrar dene | logu aç |
| `done` | diff'i aç | yeniden çalıştır |
| `blocked`, `ready`, `queued` | şimdi başlat | agent değiştir |

`blocked` görevde `şimdi başlat` bağımlılığı atlar; bu yüzden tek satırlık onay ister: `{kimlik} henüz bitmedi. yine de başlatılsın mı?`

**İzinler paneli:** agent'lar panelinin altında üç seçenek (radyo düğmesi): `her zaman sor`, `riskliyi sor, kalanı onayla`, `hepsini onayla`. Altında seçili olanın ne yaptığı ve `son istekleri göster` ile açılan son 5 istek (komut / karar · saat · oturum ya da görev). Kural açık projeye aittir. Plan panelindeki `hepsini otomatik onayla` anahtarı aynı kuralın kısayoludur: açınca `hepsini onayla` seçilir ve o an bekleyen istekler de onaylanır, kapatınca `her zaman sor`a döner.

**İzin gelince:** pencere bütün pencerelerin üstüne ve bulunulan masaüstüne gelir, klavye odağını almaz. İstek kapanınca ya da pencere odağını kaybedince olağan sırasına döner; burada cevaplanamayan soruda 10 saniye üstte kalır. Yeni istek görünür alana kaydırılır ve ilk 1 saniye `izin ver` yok sayılır. Kendiliğinden onaylanan istek pencereyi öne getirmez.

**Seçili oturum paneli:** bir oturum kartı seçilince görev panelinin yerini alır: durum hapı, ad, alanlar (`klasör`, `dal`, `son olay`), `notun` alanı (tek satır, `enter` ya da alandan çıkınca kaydedilir), oturumun kendi görev listesi, senin son mesajın, agent'ın son mesajı. Birincil düğme `claude'da aç` (`enter`); altında, oturum boştaysa, `eskilere kaldır` ya da `süren işlere al`.

### Alt çubuk

`--surface` zemin, `--r-ctl`. Solda sayılar: `{toplam} görev · {n} bitti · {n} sıra sende · {n} çalışıyor · {n} sırada` (sayılar durum renginde). Sağda klavye ipuçları `kbd` stilinde.

## Klavye

| Tuş | Eylem |
|---|---|
| `j` / `k` | Sonraki / önceki görev (faz, sonra adım sırasıyla) |
| `h` / `l` | Aynı satırda önceki / sonraki adım |
| `enter` | Seçili görevin birincil eylemi |
| `t` | Seçili görevin ikincil eylemi |
| `boşluk` | Planı duraklat / devam ettir |
| `/` | Aramaya odaklan |
| `g` `s` | "sıra sende"deki ilk göreve git |
| `?` | Kısayol listesi |
| `esc` | Aramadan / pencereden çık |

Kısayollar bir girdi odaktayken çalışmaz. Odak halkası: 2px `--accent`, 2px boşluk.

## Menü çubuğu

**İkon:** yanında "sıra sende" sayısı. Sayı 0 ise yalnızca ikon.

**Pencere** (380px geniş, `--r-pane` yerine 16px köşe, yazı `--fs`):

1. üst satır: `kule / {proje}` · sağda plan durumu
2. `sıra sende {n}` paneli: en eski bekleyen görev açılmış halde (zemin `--surface-sel`, altında birincil + ikincil düğme; izin isteğinde neye izin verildiği düğmelerin üstünde yazar), diğerleri tek satır (işaret · kimlik · başlık / durum · süre)
3. `çalışıyor {n}` paneli
4. `sırada {kimlikler}`
5. alt düğmeler: `pencereyi aç` (birincil) · `planı duraklat`

Boy içeriğe göre 160 ile 800px arasında. `diff'i aç` ve `logu aç` ana pencerede açılır. Sağ tık menüsü: `pencereyi aç`, `kule'den çık`. Ana pencereyi kapatmak uygulamadan çıkmaz.

## Bildirimler

Bir görev "sıra sende" durumlarından birine girdiğinde sistem bildirimi:

| Durum | Başlık | Metin |
|---|---|---|
| izin | `2b izin bekliyor` | `docker compose up -d postgres` |
| durdu | `1b cevap bekliyor` | agent'ın son mesajının ilk 120 karakteri |
| inceleme | `1b bitti, kontrol sende` | görev başlığı |
| kaldı | `4a kontrol kaldı` | kontrol özeti |

Plan dışı oturum turunu bitirince `{oturum} bitti`, cevap isteyince `{oturum} cevabını bekliyor` gider; gövdede sonucun cümlesi yazar. `attention_only` ikincisini gönderir. Beklemede olan oturum bildirim göndermez.

Bildirime tıklamak pencereyi açar ve görevi ya da oturumu seçer. Aynı görev için 60 sn içinde ikinci bildirim gönderilmez. Bir dakikadan eski olaylar (uygulama kapalıyken birikenler) bildirim üretmez; pencere sonucu zaten gösterir.

Sessizlik: çalışan bir görev `stale_after` boyunca olay göndermezse bir kez `3a 12 dakikadır sessiz` bildirimi gider. `config.yaml` içinde `notifications: attention_only` yalnızca yukarıdaki dört türü bırakır, `off` hepsini kapatır.

Sistem izni ilk bildirimde istenir. İzin durumu yardım penceresinde (`?`) yazar. Bildirim metinleri sistem tarafından çizildiği için `tr.ts` yerine `internal/engine/notice.go` içindedir; tepsinin sağ tık menüsü de `internal/app/windows.go` içindedir.

## Kenar durumları

| Durum | Gösterim |
|---|---|
| Proje yok | Ortada tek panel: `bir proje ekle` düğmesi ve bir cümle açıklama |
| `kule.yaml` hatalı | Plan paneli yerine hata listesi (dosya:satır + mesaj) ve `dosyayı aç` |
| Komutlar onaylanmadı | Plan panelinin altında `komutları onayla` paneli: komut listesi, `okudum, onayla`, `dosyayı aç` |
| Plan başlamadı | Tüm kartlar kesikli; plan panelinde birincil `planı başlat` |
| Hepsi bitti | Sıra sende paneli: `plan tamamlandı. {n} görev, {süre}.` |
| Hook'lar kurulu değil | Üst satırın altında şerit: `{agent} bağlı değil` + `bağla` |
| Hook kurulu, olay gelmedi | Şerit: `{agent} bağlantısı bekleniyor` + `ne yapmalı` |
| tmux yok | Şerit: `tmux kurulu değil` + `ne yapmalı` |
| Eşlenmemiş oturum | `süren işler` ya da `eski oturumlar` panelinde satır (bölüm 4) |
| Collector portu dolu | Şerit: `4317 portu kullanımda` + `başka port dene` |

### Bağlantılar penceresi

`biten görevler ne olsun` paneli plan panelinin altında çıkar: plan adı ya da biten bir görevin prompt'u değişince, veya proje menüsünden `planı baştan başlat` seçilince. İki düğmesi var: `aynı iş, sürdür` ve `baştan başlat` (K-22).

İzin isteği satır sonlarıyla ve eksiksiz yazılır; 12 satırı aşarsa kaydırılır ve altında devamı olduğu söylenir. Görünmeyen ya da yazı yönünü çeviren karakterler `\u{202e}` gibi açık yazılır.

Sağ üstteki bağlantı göstergesi bir düğmedir ve `bağlantılar` penceresini açar: olay dinleyici, claude code, codex, tmux, kulectl alt alta; her birinde durum ve gerekiyorsa tek düğme. `bağla` ve `bağlantıyı kaldır` sonrası değişen dosyanın ve yedeğin yolu burada yazar.

Hook durumu: ayar dosyasında kule girdisi yoksa `bağlı değil`; varsa ama dosya değiştiğinden beri olay gelmediyse (ve son 24 saatte de gelmediyse) `bekleniyor`; aksi halde `bağlı`.

## Daralma

- 1100px altı: sağ sütun ana sütunun altına iner.
- 760px altı: görev planı yatay kayar, plan paneli kontrolleri alt satıra geçer.
- En küçük pencere: 720×560.

## Metinler

Tüm metinler `frontend/src/i18n/tr.ts` içinde anahtarla durur. Küçük harf yazılır; özel adlar (görev başlıkları, komutlar) kullanıcının yazdığı gibi kalır. İkinci dil eklemek için yalnızca yeni bir dosya gerekir.
