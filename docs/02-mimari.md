# 02 · Mimari

## Genel resim

```mermaid
flowchart TD
    subgraph agents[Agent oturumları]
        CC[Claude Code]
        CX[Codex]
    end
    HOOK[kulectl hook]
    subgraph app[kule uygulaması]
        COL[collector<br/>127.0.0.1 HTTP]
        ADP[agents adaptörleri]
        SM[durum makinesi]
        RUN[runner<br/>zamanlayıcı]
        DB[(SQLite)]
        SNAP[snapshot]
        UI[arayüz<br/>ana pencere + menü çubuğu]
    end
    SPOOL[(spool.jsonl)]

    CC -- hook olayı --> HOOK
    CX -- hook olayı --> HOOK
    HOOK -- POST --> COL
    HOOK -. uygulama kapalıysa .-> SPOOL
    SPOOL -. açılışta .-> COL
    COL --> ADP --> SM --> DB
    DB --> SNAP --> UI
    UI -- eylem --> RUN
    SM -- görev bitti --> RUN
    RUN -- worktree + oturum başlat --> CC
    RUN -- worktree + oturum başlat --> CX
```

Akış tek yönlüdür: olay gelir, ham haliyle yazılır, normalize edilir, durum makinesinden geçer, sonuç veritabanına işlenir, arayüze yeni bir anlık görüntü (snapshot) gönderilir.

## İki ikili dosya

| İkili | Görevi |
|---|---|
| `kule` | Wails uygulaması: pencere, menü çubuğu, collector, runner. Uzun yaşar. |
| `kulectl` | Küçük CLI. Hook'ların çağırdığı şey budur; ayrıca `run`, `status`, `plan validate`, `install-hooks`, `task done` alt komutları vardır. Kısa yaşar, hızlı açılır. |

İkisi aynı Go modülünden derlenir ve `internal/` paketlerini paylaşır. `kulectl` Wails'e bağımlı değildir.

`kulectl`'in ayrı olmasının nedeni: hook komutu her araç çağrısında çalışır, milisaniyeler içinde açılıp kapanmalı ve uygulama kapalıyken de çalışabilmelidir.

## Bileşenler

### collector (`internal/collector`)

- `127.0.0.1:4317` üzerinde HTTP sunucusu. Yalnızca loopback'e bağlanır.
- Her istek `~/.kule/token` içindeki belirteci `Authorization: Bearer` başlığında taşımak zorundadır. Belirteç ilk açılışta üretilir, dosya izni `0600`.
- Uç noktalar:
  - `POST /v1/events/{agent}`: ham hook yükü. Başlıklar: `X-Kule-Task` (varsa görev kimliği), `X-Kule-Plan`.
  - `POST /v1/permission/{agent}`: izin isteği. Kullanıcı karar verene ya da süre dolana kadar açık kalır (bkz. `docs/05`).
  - `POST /v1/tasks/{id}/done`: agent'ın "bitirdim" bildirimi (`kulectl task done`).
  - `GET /v1/health`
- Gelen her olay önce `events` tablosuna ham haliyle yazılır, sonra adaptöre verilir.

### agents adaptörleri (`internal/agents/claude`, `internal/agents/codex`)

Her adaptör üç iş yapar: agent'a özgü hook yükünü ortak `state.Event` tipine çevirir, oturum açan komutu verir, ayar dosyasına yazılacak hook'ları üretir. Ortak arayüz `internal/agents/agents.go` içindeki `Adapter`; iki agent'ın hook JSON'unda aynı olan kısım `internal/agents/hookjson` içindedir.

### durum makinesi (`internal/state`)

Saf fonksiyon: `Reduce(task TaskState, ev Event, now time.Time) (TaskState, []Effect)`.

`Effect`, yan etkinin tarifidir (bildirim gönder, kontrolü çalıştır, bağımlıları aç). Yan etkiyi makine yapmaz, çağıran yapar. Ayrıntı `docs/04`.

### store (`internal/store`)

SQLite. Dosya `~/.kule/kule.db`. Şema ve göçler `docs/03` içinde. WAL modu açık; `kule` ve `kulectl status` aynı dosyayı okuyabilir.

### plan (`internal/plan`)

`kule.yaml` okur, doğrular, bağımlılık grafiğini kurar. Döngü, eksik referans, yinelenen kimlik hatalarını satır numarasıyla bildirir.

### runner (`internal/runner`)

Sürüm 2. Zamanlayıcı ve oturum yöneticisi:

- Hazır görevleri bulur, `max_parallel` sınırı içinde başlatır.
- Her görev için git worktree açar (`<proje>/.kule/worktrees/<görev>`), tmux oturumu başlatır, agent'ı içinde çalıştırır.
- Kontrol komutunu çalıştırır, çıktısını saklar.

### snapshot (`internal/snapshot`)

Veritabanından arayüzün ihtiyacı olan tek veri şeklini üretir: `PlanSnapshot`. Arayüz başka hiçbir şey sorgulamaz.

### engine (`internal/engine`)

Pencere dışındaki her şey: açık proje, `kule.yaml` izleme, olay hattı, etkilerin yürütülmesi, eylemler, snapshot'ın yayınlanması. Wails'e bağlı değildir; uçtan uca testler buradadır.

### app (`internal/app`)

Wails'e dokunan tek paket. `engine` üstünde ince bir katmandır: servisleri bağlar, pencereyi ve menü çubuğunu kurar, snapshot değiştiğinde arayüze `snapshot:changed` olayı yollar, arayüzden gelen eylemleri `engine`'e iletir. `go build -tags server` ile aynı uygulama tarayıcıda açılabilir; arayüz böyle denenir.

## Teknoloji seçimi

| Konu | Seçim | Neden |
|---|---|---|
| Masaüstü | Wails v3 | Go arka uç ile tek ikili; menü çubuğu ve pencereyi ikona bağlama desteği var |
| Arayüz | React + TypeScript + Vite | Wails şablonu hazır, agent'lar bu yığında en az hata yapıyor |
| Stil | Düz CSS + CSS değişkenleri | Tasarım birebir uygulanacak; soyutlama katmanı gereksiz |
| Veritabanı | SQLite, `modernc.org/sqlite` | CGO gerektirmez, derleme basit kalır |
| Oturum | tmux | Agent'ın etkileşimli terminali yaşar, uygulama kapansa da kopmaz, "terminale git" tek komut |
| İzolasyon | git worktree | Paralel agent'lar aynı dosyalara basmaz |
| Görev koşucu | Taskfile | Wails v3'ün kendi yapı sistemi bunu kullanıyor |

Sabitlenen sürüm Wails v3.2.0 (`go.mod`); kurulum `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0`. `wails3` yalnızca `task dev` için gerekir. Go 1.27 en az macOS 13 istediği için uygulamanın alt sınırı da macOS 13'tür. Kaynak: https://github.com/wailsapp/wails/releases

## Dizin yapısı

```
kule/
├── cmd/
│   ├── kule/            # Wails uygulaması giriş noktası
│   └── kulectl/         # CLI giriş noktası
├── internal/
│   ├── agents/          # adaptör arayüzü ve kayıt
│   │   ├── hookjson/    # iki agent'ta ortak olan hook JSON'u
│   │   ├── claude/
│   │   └── codex/
│   ├── app/             # Wails bağlama (Wails'i import eden tek paket)
│   ├── collector/
│   ├── engine/          # proje, olay hattı, etkiler, eylemler
│   ├── spool/           # uygulama kapalıyken biriken olaylar
│   ├── config/          # ~/.kule yolları ve config.yaml
│   ├── plan/
│   ├── runner/
│   ├── snapshot/
│   ├── state/
│   ├── store/
│   └── version/         # derleme bayrağıyla gelen sürüm
├── frontend/
│   ├── embed.go         # dist/ klasörünü ikiliye gömer
│   ├── src/
│   │   ├── components/  # Pane, Marker, TaskCard, ...
│   │   ├── screens/     # MainWindow, MenuBarWindow
│   │   ├── i18n/tr.ts
│   │   ├── styles/tokens.css
│   │   ├── types/snapshot.ts
│   │   └── store.ts
│   └── public/fonts/    # JetBrains Mono woff2
├── testdata/
│   ├── snapshot.json    # tasarımdaki örnek veri
│   ├── hooks/claude/    # gerçek hook yüklerinden örnekler
│   └── hooks/codex/
├── docs/  design/  tasks/
├── Taskfile.yml
└── CLAUDE.md
```

## Yerel dosyalar

```
~/.kule/
├── config.yaml          # port, varsayılan agent, bildirim ayarları
├── kule.db              # SQLite
├── token                # collector belirteci (0600)
├── spool/events.jsonl   # uygulama kapalıyken biriken olaylar
└── logs/
<proje>/
├── kule.yaml            # plan (depoya commit edilir)
└── .kule/               # .git/info/exclude ile yok sayılır
    ├── worktrees/<görev>/
    └── verify/<görev>-<zaman>.log
```

## Güvenlik notları

- Collector yalnızca loopback'te dinler ve belirteç ister; tarayıcıdaki bir sayfa ya da başka bir yerel süreç olay enjekte edememeli.
- Hook yükleri prompt ve komut içerir; veritabanı ve loglar kullanıcının ev dizininde, `0600` / `0700` izinlerle durur.
- Kule, agent ayar dosyalarını değiştirmeden önce yedek alır ve yalnızca kendi eklediği girdileri kaldırır.
- Plan dosyasındaki `verify` komutu kabukta çalışır. Plan dosyası başkasının deposundan gelmiş olabilir: komutlar pencerede gösterilir ve kullanıcı onaylayana kadar o planda hiçbir görev başlamaz, hiçbir kontrol çalışmaz. Komutlardan biri değişirse (örneğin `git pull` sonrası) onay yeniden istenir; onay `plans.trusted_hash` içinde durur.
