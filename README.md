# kule

Birden fazla kodlama agent'ını (Claude Code, Codex) bir plana göre paralel yöneten masaüstü uygulaması.

`1a → 1b → 1c` gibi sıralı görevleri fazlara bölersin; kule sırası gelen görevi uygun agent'ta başlatır, hangi agent'ın ne durumda olduğunu gösterir ve senden bir şey beklendiğinde haber verir.

> "kule" çalışma adıdır. Bu klasörde henüz kod yok: burası Claude Code'un uygulamayı sıfırdan yazması için hazırlanmış doküman, tasarım ve görev planıdır.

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

## Nasıl başlanır

1. Bu klasörde bir git deposu aç: `git init && git add -A && git commit -m "docs: project brief"`.
2. Claude Code'u bu klasörde başlat ve ilk görevi ver:

   ```
   tasks/faz-0-iskelet.md içindeki 0a görevini yap.
   ```

   `CLAUDE.md` görevin nasıl yürütüleceğini zaten anlatıyor; ek açıklama gerekmez.
3. Faz 0 bitince `tasks/PLAN.md` içindeki paralel çalışma düzenine göre birden fazla agent'a aynı anda görev verebilirsin.
4. Genel durumu görmek için: `sh tasks/durum.sh`

## Önce bunlara karar ver

`docs/07-kararlar.md` içindeki "açık sorular" bölümünde senin karar vermen gereken birkaç nokta var (oturumların tmux ile yönetilmesi, ilk sürümde yalnızca macOS, uygulamanın adı). Varsayılanlar yazılı; değiştirmek istersen kodlamaya başlamadan önce orayı güncelle.
