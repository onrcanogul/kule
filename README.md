# kule

Birden fazla kodlama agent'ını (Claude Code, Codex) bir plana göre paralel yöneten masaüstü uygulaması.

`1a → 1b → 1c` gibi sıralı görevleri fazlara bölersin; kule sırası gelen görevi uygun agent'ta başlatır, hangi agent'ın ne durumda olduğunu gösterir ve senden bir şey beklendiğinde haber verir.

> "kule" çalışma adıdır. Yalnızca macOS.

## Sürüm 1 nasıl kullanılır

Sürüm 1'de agent'ları sen başlatırsın, kule durumlarını izler ve sıra sana gelince söyler.

1. **Derle ve aç** (gerekenler `CLAUDE.md` içinde):

   ```sh
   task build && open bin/kule.app
   ```

2. **Plan yaz.** Projenin kök dizinine `kule.yaml` koy; biçimi `docs/03-veri-modeli.md` içinde, küçük bir örnek `testdata/demo/kule.yaml` içinde. Uygulamada projeyi ekle.

3. **Hook'ları kur** (proje dizininde, bir kez):

   ```sh
   /Applications/kule.app/Contents/MacOS/kulectl install-hooks
   ```

   Claude Code için projedeki `.claude/settings.local.json`, Codex için `~/.codex/hooks.json` değişir; önceki hali yanına yedeklenir. Codex açılışta yeni hook'ları sorar: gözden geçirip güven, yoksa çalışmazlar. Geri almak için `kulectl uninstall-hooks`.

4. **Görevi başlat:**

   ```sh
   ~/.kule/bin/kulectl run 1a
   ```

   Görevin agent'ı, görevin prompt'uyla açılır ve oturum göreve bağlanır. Kendi komutunu vermek istersen: `kulectl run 1a -- claude --model opus`.

5. **Pencereye bak.** İzin ya da cevap bekleyen görev "sıra sende" listesine çıkar. İş bitince kontrol komutunu çalıştır, `bitti say` de; sıradaki görev açılır.

Kule kapalıyken de agent'lar etkilenmez; olaylar `~/.kule/spool` içinde birikir ve açılışta okunur. Terminalden durum görmek için `kulectl status`.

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
