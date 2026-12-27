# design

| Dosya | Ne |
|---|---|
| `ana-pencere.png` | Ana pencere, 1360×1020, 1:1 piksel |
| `menu-cubugu.png` | Menü çubuğu penceresi, 380×540, 1:1 piksel |
| `kaynak/ana-pencere.dc.html` | Ana pencerenin tasarım kaynağı |
| `kaynak/menu-cubugu.dc.html` | Menü çubuğu penceresinin tasarım kaynağı |

## Kaynak dosyalar hakkında

`.dc.html` dosyaları Claude'un tasarım tuvalinden alındı. Tarayıcıda tek başlarına açılmazlar (tuvalin çalışma zamanına bağlılar); **okunmak için** buradalar:

- Her ölçü, renk ve boşluk satır içi `style="..."` olarak yazılı. Bir değerden emin değilsen buraya bak.
- Dosyanın sonundaki `<script type="text/x-dc">` bloğu örnek veriyi ve durum → renk/şekil eşlemesini içerir.
- `{{ ... }}` ifadeleri veri bağlamadır; `<sc-for>` döngü, `<sc-if>` koşuldur. Bunları React'e çevir, sözdizimini taşıma.

Örnek veri (shop-api projesi, 4 faz, 9 görev) `testdata/snapshot.json` dosyasının da kaynağıdır; görev 0b bu veriyi `PlanSnapshot` tipine çevirir.

## Tasarımda olup henüz kararlaştırılmamış olanlar

- Ekran görüntüsündeki plan çubuğu kontrolleri (sayaç, anahtar, duraklat) tasarımda çalışır halde ama gerçek davranışları `docs/04` içindeki zamanlayıcı kurallarına bağlı.
- "planı düzenle" düğmesinin açacağı ekranın tasarımı yok.
- İlk kurulum (hook bağlama) ekranının tasarımı yok; `docs/06` içindeki "kenar durumları" tablosu geçici çözümü tarif eder.
