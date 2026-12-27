# 07 · Kararlar ve açık sorular

Bir karar değiştiğinde satırı silme; yeni satır ekle ve eskisine "geçersiz, bkz. K-xx" yaz.

## Verilen kararlar

| No | Tarih | Karar | Neden |
|---|---|---|---|
| K-01 | 2026-12-27 | Masaüstü uygulaması, Wails ile | Go arka uç tek ikili; menü çubuğu desteği |
| K-02 | 2026-12-27 | Durum, agent'ın beyanından değil hook olaylarından türetilir | Agent dosya güncellemeyi unutur; hook'lar deterministiktir |
| K-03 | 2026-12-27 | Biten tur "bitti" sayılmaz; görev kontrol komutu geçince biter | Tur, soru sormak için de biter |
| K-04 | 2026-12-27 | Uygulama kapalıyken hook olayları dosyada birikir, açılışta içeri alınır | Ayrı bir arka plan servisi gerekmesin |
| K-05 | 2026-12-27 | Görsel yön: "terminal ruhu", koyu, monospace, yuvarlak köşeli, pastel | Sarı-siyah köşeli tasarım sert bulundu |
| K-06 | 2026-12-27 | Uygulama yalnızca izlemez, planı paralel yürütür | Kullanıcı isteği |
| K-07 | 2026-12-27 | Pano satırı = faz (iş kolu), sütun = faz içi sıra; agent kartta yazar | İşler `1a, 1b, 1c` diye sıralı veriliyor |
| K-08 | 2026-12-27 | Teslim iki aşamalı: sürüm 1 izle + bildir, sürüm 2 başlat + yönet | İkinci aşama oturum yönetimi ve izin köprüsü gerektiriyor; birincisi tek başına işe yarar |
| K-09 | 2026-12-27 | "sıra sende" her yerde en eski en üstte sıralanır; örnek veri de böyledir | İki tasarım görüntüsü birbirinden farklı sırada; `docs/01`, `docs/03` ve `docs/06` aynı kuralı söylüyor |
| K-10 | 2026-12-27 | Snapshot cümle yerine tür + ayrıntı taşır | Arayüz metinlerinin tek yeri `tr.ts` |
| K-11 | 2026-12-27 | Geçiş tablosuna eksik satırlar eklendi (terminalde verilen izin, `bitti say`, `yeniden başlat`, `launching`) | `docs/06` düğmeleri ve gerçek hook sırası bu geçişleri gerektiriyor |
| K-12 | 2026-12-27 | En düşük macOS sürümü 13 | Go 1.27 daha eskisini desteklemiyor |
| K-13 | 2026-12-27 | Uygulama mantığı `internal/engine` içinde, `internal/app` yalnızca Wails katmanı | Bütün akış penceresiz test edilebilsin |
| K-14 | 2026-12-27 | Oturum eşlemede worktree yolu `KULE_TASK_ID`'den önce gelir; Codex `--no-daemon` ile açılır | Codex'in ortak sunucusu her hook'a ilk oturumun ortamını veriyor |
| K-15 | 2026-12-27 | `kulectl task done` çağrısı araç hook'undan da tanınır | Komut agent'ın sandbox'ı içinde kule'ye ulaşamayabilir, hook her zaman ulaşır |
| K-16 | 2026-12-27 | Bildirim ve tepsi menüsü metinleri Go tarafında durur | Bunları arayüz değil sistem çiziyor; `tr.ts` Go'dan okunamıyor |
| K-17 | 2026-12-27 | V-01 (tmux), V-02 (yalnızca macOS) ve V-04 (worktree) varsayılanları geçerli sayıldı | Kullanıcı bütün fazların sorulmadan yürütülmesini istedi |
| K-18 | 2026-12-27 | `.kule/` ve worktree'deki hook ayarı `.git/info/exclude` ile yok sayılır; projenin `.gitignore` dosyasına dokunulmaz | Soru sormadan çalışır, başkalarıyla paylaşılan bir dosyayı değiştirmez |
| K-19 | 2026-12-27 | Oturum adı `kule-<plan>-<plan no>-<görev>` | Aynı adlı iki plan aynı tmux oturumuna düşmesin |
| K-20 | 2026-12-27 | Prompt ekinde agent'tan işini görev dalında commit etmesi istenir | Bağlı görev bu dalın commit'lerinden açılıyor; commit edilmeyen iş ona geçmez |
| K-21 | 2026-12-27 | İzin köprüsü varsayılan olarak açık | Claude Code hook beklerken soruyu terminalde de gösteriyor, takılmış görünmüyor |
| K-22 | 2026-12-27 | Plan adı ya da biten bir görevin prompt'u değişirse kule sorar: sürdür ya da baştan başlat. Cevap gelene kadar yeni görev başlamaz | `1a, 1b` kimlikleri her planda yinelenir; sormadan eşlemek yapılmamış işi bitmiş gösteriyordu |
| K-23 | 2026-12-27 | Oturum adı `kule-<plan>-<görev>-<görev no>` (K-19'un yerine) | Uzun adlar kesilince iki görev aynı oturuma düşüyor, biri açılırken öbürü kapanıyordu |
| K-24 | 2026-12-27 | `~/.kule/bin/kulectl` uygulamanın içine bağlantı değil kopyadır; her açılışta tazelenir (K-04'ü uygular) | Uygulama taşınınca, silinince ya da `.dmg` çıkarılınca hook'lar çalışmaya devam etmeli |
| K-25 | 2026-12-27 | İzin cevabı ekranda görünen isteğin numarasını taşır; istek ekranda eksiksiz ve satır sonlarıyla gösterilir. Soru değiştikten sonraki 1 saniyede "izin ver" yok sayılır | Görülmemiş bir komuta izin verilmesin |
| K-26 | 2026-12-27 | Agent'lar ve kontroller kullanıcının kabuğundaki bütün ortamı görür | Finder'dan açılan uygulamada `JAVA_HOME`, vekil sunucu ve anahtarlar eksik kalıyordu |
| K-27 | 2026-12-27 | 60 saniye haber vermeyen açılış `no_signal` olarak sıra sende'ye düşer | Klasöre güven sorusunda bekleyen agent yuvayı sessizce tutuyordu |
| K-28 | 2026-12-27 | Planda `settings.base` ile başlangıç dalı seçilir; yazılmazsa ana dal | Çalışması başka bir dalda duran projede agent'lar boş ya da eski koda düşüyordu |
| K-29 | 2026-12-27 | Kule'nin açmadığı oturumlar da adı ve durumuyla izlenir; cevap yine kendi penceresinde verilir. Elle göreve bağlanan oturum listede kalır ve ayrılabilir | Kullanıcı bütün oturumlarını tek yerde görmek istiyor; klasör yolu hangisi olduğunu söylemiyordu |
| K-30 | 2026-12-27 | Oturum listesi Claude'unkiyle eşlenir: açık olanlar `claude agents --json`, boştakiler masaüstü uygulamasının kayıtlarından | Hook'lar boşta duran oturumu bildirmiyor; kullanıcı kule'de Claude'daki listenin aynısını bekliyor. Kayıt biçimi belgesiz, bu yüzden okunamazsa sessizce atlanır |
| K-31 | 2026-12-27 | Kule'nin açmadığı oturumlar görev planı panelinde kart olur, seçilince ayrıntısı Claude'un kaydından okunur | Kullanıcı bütün işini panoda görmek istiyor. Plan görevi sayılmazlar: sıraları, bağımlılıkları ve kontrolleri yok, kule onları başlatıp durduramaz |
| K-32 | 2026-12-27 | Oturumlar plan panosundan ayrıldı: `süren işler` ve `eski oturumlar` panelleri. Oturumu elle göreve bağlama kaldırıldı (K-29 ve K-31'in bu kısımlarının yerine geçer) | 17 oturum plan görevleriyle aynı panoda yönetilemiyordu; bağlanan oturumların mesajları görevlere karışıyordu. Worktree içinde açılan oturum göreve kendiliğinden bağlanmaya devam eder |
| K-33 | 2026-12-27 | Plan dışı oturumların izin istekleri de kule'den cevaplanır (K-29'un bu kısmının yerine geçer). Proje başına otomatik onay: `ask` (varsayılan), `safe`, `all`; her biri kayda geçer. İzin gelince pencere öne çıkar ama klavyeyi almaz | Oturumlar arasında izin aramak kule'nin çözmesi gereken sorun. Klavye alınsaydı başka uygulamaya basılan enter izin verebilirdi. Kural kullanıcıya aittir: `kulectl`'de komutu yoktur, agent değiştiremesin |
| K-34 | 2026-12-27 | Duran oturumun sonucu (sana soruyor, beklemede, bitti) kendi kaydından kurallarla okunur ve bildirilir | `Stop` hepsinde aynı gelir, kullanıcı farkı bakarak anlayamıyordu. Modele sormak ücretli olurdu ve kaydı dışarı gönderirdi; kural yanılabildiği için okunduğu cümle gösterilir |
| K-35 | 2026-12-27 | Tek boyut (14px) yerine iki boyut: 13px ve açıklamalar için 12px; seçili görev kimliği 40'tan 20px'e, düğmeler 40'tan 30px'e iner. Yazı ailesi aynı kalır. Seni bekleyen oturum süren işlerde tekrarlanmaz | Gerçek kullanımda ekran iri ve karışık geldi: aynı boydaki satırlar ayırt edilmiyor, aynı oturum iki kez görünüyordu |
| K-36 | 2026-12-27 | Ana pencere iki ekrandır: oturumlar (varsayılan) ve görev planı. Oturumlar plan olmadan da listelenir | Kullanıcı kule'yi kendi Claude oturumlarını izlemek için kullanıyor, plan parçaları ekranı dolduruyordu. Plan silinmedi: başlatılınca ekranı yine öne gelir |

## Varsayılanlar (değiştirmek istersen kodlamadan önce söyle)

Bunlar dokümanlara yazıldı ama senin onayından geçmedi.

| No | Varsayılan | Alternatif | Etkilediği görevler |
|---|---|---|---|
| V-01 | Oturumlar **tmux** içinde yaşar | Uygulama içi terminal (xterm.js + pty); daha bütünleşik ama çok daha fazla iş | 5a, 5b, 6c |
| V-02 | İlk sürüm **yalnızca macOS** | Windows için tmux yerine ConPTY katmanı gerekir | 5a, 7c |
| V-03 | Arayüz **React + TypeScript** | Svelte (daha küçük paket) | faz 2 |
| V-04 | Her görev kendi **git worktree**'sinde çalışır | Tek çalışma dizini; paralel agent'lar birbirinin dosyasına basar | 5a |
| V-05 | Claude Code hook'ları **proje yerelinde**, Codex hook'ları **kullanıcı düzeyinde** | İkisi de kullanıcı düzeyinde | 3d |
| V-06 | Veri dizini `~/.kule/` | `~/Library/Application Support/kule` | 1b |
| V-07 | Collector portu **4317** | Rastgele port + dosyaya yazma | 3a |
| V-08 | Arayüz dili **Türkçe**, metinler ayrı dosyada | İlk günden İngilizce | 2a |
| V-09 | Uygulama adı **kule** | | her yer |

## Açık sorular

1. ~~İzin köprüsü beklerken terminal ne gösteriyor?~~ Ölçüldü (K-21, `docs/05` bölüm 5).
2. **Birden fazla bağımlılığı olan görevin tabanı.** `needs: [2a, 1a]` olan görevin worktree'si hangi daldan açılacak? Şimdilik ilki; diğerlerini kullanıcı birleştirir. Otomatik birleştirme çakışma riski taşıyor.
3. **Biten görevin dalı ne zaman ana dala girer?** Kule birleştirme yapmıyor. `1b`, `1a`'nın dalından açıldığı için zincir kendi içinde tutarlı; ama fazlar arası bağımlılıkta kullanıcı birleştirmeyi unutursa `needs` olan görev eski tabandan başlar.
4. **Plan düzenleme ekranı.** Tasarımı yok. Sürüm 1'de `kule.yaml` elle yazılıyor. Ekran tasarlanmadan 7d başlamaz.
5. **Agent bazlı görünüm.** Panoyu "satır = agent" olarak gösteren ikinci görünüm isteniyor mu? Veri modeli buna hazır (`agents` alanı); yalnızca arayüz işi.
6. **Satış.** Lisans modeli, imzalama ve notarization, otomatik güncelleme, İngilizce arayüz. Sürüm 2 çalışmadan karar gerekmiyor.
   - `task dist` bugün geçici (ad-hoc) imzalı bir `.dmg` üretir. İndiren kişi ilk açılışta Gatekeeper uyarısı görür ve *Sistem Ayarları > Gizlilik ve Güvenlik > Yine de Aç* demek zorunda kalır.
   - Uyarısız dağıtım için gerekenler: Apple Developer Program üyeliği; `Developer ID Application` sertifikası; `codesign --options runtime --timestamp` ile önce `kulectl`, sonra `kule`, sonra paket (`--deep` kullanmadan); `.dmg`'nin `xcrun notarytool submit --wait` ile gönderilmesi ve `xcrun stapler staple`.
   - Hardened runtime altında WebView ve agent başlatma için ek yetki gerekmemesi bekleniyor, ama denenmedi.
   - Bildirim izni ve Codex'in hook güveni imzaya değil paket kimliğine ve komut yoluna bağlı; imza eklenince yeniden sorulup sorulmadığına bakılmalı.
7. **Maliyet ve kota.** Paralel agent'lar abonelik kotasını hızlı tüketir. Kule kota bilgisini gösterebilir mi? Hook yüklerinde bu bilgi var mı, araştırılmadı.
