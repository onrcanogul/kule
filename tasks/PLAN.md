# Görev planı

32 görev, 8 faz. Her görev tek bir agent oturumunda bitecek büyüklükte ve kendi doğrulama komutuna sahip.

## Fazlar

| Faz | Dosya | Görevler | Sürüm |
|---|---|---|---|
| 0 · iskelet | `faz-0-iskelet.md` | 0a, 0b | 1 |
| 1 · çekirdek | `faz-1-cekirdek.md` | 1a, 1b, 1c, 1d | 1 |
| 2 · arayüz | `faz-2-arayuz.md` | 2a, 2b, 2c, 2d | 1 |
| 3 · toplayıcı ve hook'lar | `faz-3-toplayici.md` | 3a, 3b, 3c, 3d, 3e, 3f | 1 |
| 4 · menü çubuğu ve bildirim | `faz-4-menu-cubugu.md` | 4a, 4b, 4c | 1 |
| 5 · çalıştırıcı | `faz-5-calistirici.md` | 5a, 5b, 5c, 5d, 5e | 2 |
| 6 · izinler ve eylemler | `faz-6-izinler.md` | 6a, 6b, 6c, 6d | 2 |
| 7 · ürünleştirme | `faz-7-urunlestirme.md` | 7a, 7b, 7c, 7d | sonra |

**Sürüm 1 = faz 0–4:** agent'ları sen başlatırsın (`kulectl run 1b`), kule izler ve bildirir.
**Sürüm 2 = faz 5–6:** kule planı kendisi yürütür.

## Bağımlılık haritası

```mermaid
flowchart LR
    0a --> 0b
    0b --> 1a & 1b & 1c & 2a
    1a & 1b & 1c --> 1d
    2a --> 2b --> 2c
    2c & 1d --> 2d
    1b --> 3a
    1c --> 3b & 3c
    3a --> 3d
    3a & 3b & 3c & 1d --> 3e
    3d & 3e & 2d --> 3f
    2d --> 4a
    3e --> 4b
    3e & 4a --> 4c
    1b --> 5a
    5a & 3b & 3c --> 5b
    1d --> 5c
    5b & 5c & 3e --> 5d
    5d & 2d --> 5e
    3e & 3d --> 6a --> 6b
    5d --> 6c
    6a & 6c --> 6d
    2d & 1a --> 7a
    3d & 7a --> 7b
    4a --> 7c
    7a --> 7d
```

Faz içinde görevler varsayılan olarak sıralı değildir; geçerli olan bu haritadır. Her görevin **Bağlı** satırı aynı bilgiyi taşır.

## Paralel çalışma düzeni

Aynı dalgadaki görevler aynı anda farklı agent'lara verilebilir.

| Dalga | Görevler | Not |
|---|---|---|
| 1 | 0a | Tek başına. Tüm bağımlılıkları `go.mod` ve `package.json` içine burada ekle ki sonraki görevler bu dosyalarda çakışmasın. |
| 2 | 0b | Tek başına. Sözleşme tipleri herkesin ortak zemini. |
| 3 | 1a · 1b · 1c · 2a | Dört ayrı paket, çakışma yok. |
| 4 | 1d · 2b · 3a · 3b · 3c · 5a | 3b ve 3c birbirinin aynası; iki agent'a ver. |
| 5 | 2c · 3d · 5c | |
| 6 | 2d · 3e · 5b | 2d ve 3e ikisi de `internal/app` dosyasına dokunur: sırayla birleştir. |
| 7 | 3f · 4a · 4b · 5d · 7a | **3f bittiğinde sürüm 1 çalışır.** |
| 8 | 4c · 5e · 6a · 6c · 7b · 7c | |
| 9 | 6b · 6d · 7d | **6d bittiğinde sürüm 2 çalışır.** |

Önerilen agent sayısı: dalga 3–6 için üç, sonrası için iki.

### Çakışma noktaları

| Dosya | Kim dokunur | Önlem |
|---|---|---|
| `go.mod`, `package.json` | herkes | 0a'da hepsi eklenir; sonradan ekleyen görev bunu **Not** satırına yazar |
| `internal/app/*.go` | 2d, 3e, 4a, 4b, 5e, 6d | Aynı dalgada olanları sırayla birleştir |
| `frontend/src/i18n/tr.ts` | tüm arayüz görevleri | Anahtarlar bölüm bölüm durur; her görev kendi bölümüne ekler |
| `internal/snapshot` tipleri | 0b sonrası kimse | Değişiklik gerekiyorsa ayrı küçük bir görev aç |

Her görev kendi dalında (`task/<kimlik>-<ad>`) ve tercihen kendi worktree'sinde yapılır:

```sh
git worktree add ../kule-1a -b task/1a-plan-parser
cd ../kule-1a && claude "tasks/faz-1-cekirdek.md içindeki 1a görevini yap."
```

## Bir görevi vermek

Tek satır yeter; kurallar `CLAUDE.md` içinde:

```
tasks/faz-1-cekirdek.md içindeki 1a görevini yap.
```

Agent bitirdiğinde: doğrulama komutunun çıktısına bak, diff'i oku, dalı ana dala birleştir. Bir sonraki dalgayı birleştirmeden sonra başlat ki yeni worktree güncel tabandan açılsın.

## Durumu görmek

```sh
sh tasks/durum.sh
```

Her görevin `Durum:` satırını okur ve özet basar. Kule çalışır hale geldiğinde (dalga 7 sonrası) kalan planı kule'nin kendisiyle yürütebilirsin: `tasks/plan.yaml` aynı planın kule formatındaki halidir.

## Görev biçimi

```markdown
### 1a · Başlık
- **Durum:** bekliyor            ← bekliyor | sürüyor | bitti
- **Bağlı:** 0b                  ← bitmeden başlanmaz
- **Dal:** `task/1a-...`
- **Oku:** hangi doküman bölümleri
- **Yap:** kapsam
- **Kabul:** bitmiş sayılması için gerekenler
- **Doğrula:** çalıştırılacak komut
- **Not:** agent'ın bıraktığı notlar
```
