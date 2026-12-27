# kule: Claude Code için proje kuralları

Bu depo, birden fazla kodlama agent'ını bir plana göre paralel yöneten bir masaüstü uygulamasıdır. Ürünün ne olduğu `docs/01-urun.md`, nasıl kurulduğu `docs/02-mimari.md` içinde yazar. Kod yazmadan önce ilgili dokümanı oku; dokümanla çelişen bir şey yapman gerekiyorsa önce dokümanı güncelle ve nedenini `docs/07-kararlar.md` içine yaz.

## Teknoloji

- **Masaüstü kabuğu:** Wails v3 (Go arka uç + sistem WebView). Sürümü `go.mod` içinde sabitle.
- **Arka uç:** Go. SQLite için `modernc.org/sqlite` (CGO yok), YAML için `gopkg.in/yaml.v3`.
- **Arayüz:** React + TypeScript + Vite. Stil düz CSS ve `docs/06-arayuz.md` içindeki token'larla yazılır. UI kütüphanesi, Tailwind ve ikon paketi kullanma.
- **Hedef platform:** ilk sürümde yalnızca macOS.

Bir kütüphanenin ya da CLI'ın (Wails, Claude Code, Codex, tmux) davranışından emin değilsen ezberden yazma, güncel dokümanına bak. Hook formatları `docs/05-agent-entegrasyonu.md` içinde kaynak bağlantılarıyla yazılı.

## Dil

- Kod, tanımlayıcılar, yorumlar ve commit mesajları İngilizce.
- Arayüz metinleri Türkçe ve küçük harf; hepsi `frontend/src/i18n/tr.ts` içinde durur, bileşenlere gömülmez.
- Dokümanlar (`docs/`, `tasks/`) Türkçe.

## Görev nasıl yürütülür

Görevler `tasks/faz-*.md` dosyalarında, `0a`, `1b` gibi kimliklerle durur. Sana bir görev kimliği verildiğinde:

1. Görevin **Bağlı** satırındaki görevlerin `Durum: bitti` olduğunu kontrol et. Değilse dur ve söyle.
2. **Oku** satırındaki doküman bölümlerini oku.
3. **Dal** satırındaki adla bir dal aç (`task/<kimlik>-<kısa-ad>`).
4. Yalnızca o görevin kapsamını yap. Başka görevin işine girme; gördüğün ama kapsam dışı kalan sorunları görev dosyasındaki **Not** satırına yaz.
5. **Doğrula** komutunu çalıştır. Geçmeden görevi bitmiş sayma.
6. Görevin `Durum:` satırını güncelle (`bekliyor` → `sürüyor` → `bitti`) ve commit at.

Görev bitince kısa bir özet ver: ne yapıldı, ne doğrulandı, açık kalan ne var.

## Kod kuralları

- **Katman sınırı:** `internal/` altındaki paketler Wails'i import etmez. Wails'e dokunan tek yer `internal/app`. Böylece çekirdek, arayüz olmadan test edilir.
- **Durum makinesi saf fonksiyondur:** `internal/state` içinde dosya, ağ, saat erişimi yoktur. Zaman dışarıdan parametre olarak gelir.
- **Olaylar önce yazılır:** bir hook olayı geldiğinde önce ham haliyle `events` tablosuna eklenir, sonra yorumlanır. Olay tablosu yalnızca eklenir, güncellenmez.
- **Agent farkı adaptörde kalır:** Claude Code ve Codex'e özgü her şey `internal/agents/<ad>` içinde durur. Başka paketler normalize edilmiş olayları görür.
- **Hata yutma:** hata ya döndürülür ya da bağlamıyla loglanır. Hook yolu istisnadır: hook komutu hiçbir koşulda agent'ı bloklamamalı ve sıfırdan farklı kodla çıkmamalıdır (bkz. `docs/05`).
- **Test:** her `internal/` paketinin tablo güdümlü testi olur. Durum makinesi ve plan doğrulayıcı için test yazmadan görev bitmez.
- **Arayüz sözleşmesi:** arka uç ile arayüz arasındaki tek veri şekli `PlanSnapshot`'tır (`docs/03`). Go tipini değiştirirsen TypeScript tipini ve `testdata/snapshot.json` dosyasını aynı commit'te güncelle.

## Arayüz kuralları

- Tasarımın doğrusu `design/ana-pencere.png` ve `design/menu-cubugu.png`. Renk, boşluk ve yazı değerleri `docs/06-arayuz.md` içinde; şüphede `design/kaynak/*.dc.html` dosyalarındaki satır içi stillere bak.
- Tek yazı ailesi (JetBrains Mono) ve iki boyut: 13px, açıklamalar 12px (`--fs`, `--fs-small`). Hiyerarşi bununla, renk ve kalınlıkla kurulur. Gradyan, gölge, cam efekti, emoji yok.
- Durum her zaman hem şekil hem renk hem metinle gösterilir; yalnızca renge güvenme.
- Tıklanabilen her şey gerçek `<button>` ya da `<a>` olur ve klavyeyle erişilir.
- Yazı tipi dosyaları uygulamayla birlikte paketlenir; çalışma anında ağdan hiçbir şey yüklenmez.

## Komutlar

Gerekenler: Go 1.26+, Node 20.19+, `task` (`brew install go-task`), `wails3` (`go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0`, `PATH` üzerinde). Değişirse bu bölümü güncelle.

```sh
task dev              # uygulamayı geliştirme modunda aç
task build            # bin/kule.app üret (arm64 + amd64)
task dist             # bin/kule-<sürüm>.dmg üret (sürüm git etiketinden gelir: vX.Y.Z)
task icons            # ikonları build/icon/draw.swift'ten yeniden çiz
task test             # bütün testler
task lint             # gofmt, vet, Wails import sınırı
go test ./...         # arka uç testleri
go test -tags integration ./internal/runner   # gerçek git ve tmux ile
cd frontend && npm test       # arayüz testleri
cd frontend && npm run build  # tip kontrolü + derleme
sh tasks/durum.sh     # görev durum özeti
```
