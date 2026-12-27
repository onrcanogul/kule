# kule

Birden fazla kodlama agent'ını (Claude Code, Codex) bir plana göre paralel yöneten masaüstü uygulaması.

`1a → 1b → 1c` gibi sıralı görevleri fazlara bölersin; kule sırası gelen görevi uygun agent'ta başlatır, hangi agent'ın ne durumda olduğunu gösterir ve senden bir şey beklendiğinde haber verir.

> "kule" çalışma adıdır. Yalnızca macOS.

## Nasıl kullanılır

1. **Derle ve aç** (gerekenler `CLAUDE.md` içinde). Görevleri kule'nin açabilmesi için `tmux` da gerekir: `brew install tmux`.

   ```sh
   task build && open bin/kule.app
   ```

2. **Projeyi ekle.** Bir git deposunun klasörünü seç. `kule.yaml` yoksa kule açıklamalı bir örnek oluşturmayı önerir; biçimi `docs/03-veri-modeli.md` içinde.

3. **Agent'ları bağla.** Sağ üstteki `bağlantı açık` düğmesi neyin eksik olduğunu gösterir. `bağla`, agent'ın ayar dosyasına kule'nin hook'larını ekler ve önceki hali yedekler; `bağlantıyı kaldır` geri alır. Codex ayrıca güven ister: codex'i aç, `/hooks` yaz, kule hook'larına güven.

4. **Komutları onayla ve planı başlat.** Plandaki kontrol komutları sen onaylamadan çalışmaz. Başlayınca kule her görevi kendi git worktree'sinde ve tmux oturumunda açar, biten görevin ardındakini kendiliğinden başlatır.

5. **"sıra sende" listesine bak.** İzin isteğini pencereden cevapla, kontrolü geçmeyen görevi hatasıyla birlikte agent'a geri gönder, farkı ve logu oku. `terminale git` o görevin oturumunu Terminal'de açar.

Her görev kendi dalında (`task/<kimlik>-<ad>`) biter; dalları birleştirmek sana kalır.

Kule kapalıyken agent'lar etkilenmez; olaylar `~/.kule/spool` içinde birikir ve açılışta okunur. Görevi kendi terminalinde açmak istersen `kulectl run 1a`, durum için `kulectl status`.

### Ayarlar

İsteğe bağlı `~/.kule/config.yaml`; değişiklik uygulama yeniden açılınca geçerli olur. Yazılmayan ayar varsayılanında kalır:

```yaml
port: 4317
notifications: all        # all | attention_only | off
stale_after: 10m          # bu kadar sessiz kalan görev işaretlenir
permission_bridge: on     # off: izinler yalnızca terminalde sorulur
permission_wait: 60s      # pencerede cevap için beklenen süre, sonra terminale düşer
verify_timeout: 10m
terminal: Terminal        # iTerm, Ghostty, Alacritty, kitty, WezTerm ya da "{command}" içeren bir komut
agents:
  claude:
    command: ["claude", "--model", "opus", "{prompt}"]
```

## Klasörde ne var

| Yol | İçerik |
|---|---|
| `CLAUDE.md` | Claude Code'un her oturumda okuduğu proje kuralları |
| `docs/01-urun.md` | Ürün: problem, kavramlar, kapsam |
| `docs/02-mimari.md` | Bileşenler, teknoloji seçimi, dizin yapısı |
| `docs/03-veri-modeli.md` | `kule.yaml` plan formatı, SQLite şeması, arayüz sözleşmesi |
| `docs/04-durum-makinesi.md` | Görev durumları, geçişler, zamanlayıcı kuralları |
| `docs/05-agent-entegrasyonu.md` | Claude Code ve Codex hook'ları, oturum başlatma, izin köprüsü |
| `docs/06-arayuz.md` | Ekranlar, bileşenler, renk ve yazı token'ları, klavye |
| `docs/07-kararlar.md` | Verilen kararlar ve açık sorular |
| `design/` | Ekran görüntüleri ve tasarımın kaynak dosyaları |
| `tasks/PLAN.md` | Fazlar, bağımlılık haritası, paralel çalışma düzeni |
| `tasks/faz-*.md` | Her görev: amaç, kabul kriterleri, doğrulama komutu |
| `tasks/plan.yaml` | Aynı planın kule formatındaki hali |

## Geliştirme

Komutlar ve kurallar `CLAUDE.md` içinde. Görevlerin durumu: `sh tasks/durum.sh`. Verilen kararlar ve açık sorular: `docs/07-kararlar.md`.
