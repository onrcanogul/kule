# 01 · Ürün

## Problem

Bir projede birden fazla kodlama agent'ı çalıştırırken iki şey kaybolur:

1. **Kim ne durumda?** Hangi agent çalışıyor, hangisi izin bekliyor, hangisi bitirdi, hangisi takıldı.
2. **Sırada ne var?** İşler `1a → 1b → 1c` gibi sıralı veriliyor; `1a` bittiğinde `1b`'yi kimin, ne zaman başlatacağı akılda tutuluyor.

Sonuç: terminal sekmeleri arasında dolaşmak, biten işi geç fark etmek, izin bekleyen agent'ı unutmak.

## Çözüm

Kule iki iş yapar:

- **İzler:** agent'ların yaşam döngüsü olaylarını (hook'lar) dinler ve her görevin durumunu bunlardan türetir. Agent'ın "bitirdim" demesine güvenmez; biten işi bir kontrol komutuyla doğrular.
- **Yönetir:** bir plan dosyasını okur, bağımlılığı biten görevi boş agent yuvasında kendisi başlatır, aynı anda çalışan agent sayısını sınırlar.

## Kavramlar

| Kavram | Anlamı |
|---|---|
| **proje** | Diskte bir git deposu. İçinde bir `kule.yaml` bulunur. |
| **plan** | Bir projede yapılacak işlerin tamamı: fazlar ve görevler. |
| **faz** | Birbirine sırayla bağlı görevlerin oluşturduğu iş kolu. Fazlar birbirine paralel ilerler. |
| **görev** | Bir agent'a verilen tek iş: kimlik (`1b`), başlık, prompt, kontrol komutu, agent. |
| **agent** | Görevi yapan araç: `claude` (Claude Code) ya da `codex`. |
| **oturum** | Bir görev için açılmış agent çalışması. Kendi git worktree'sinde ve kendi terminal oturumunda yaşar. |
| **kontrol** | Görev bitince çalışan komut (test, build). Geçerse görev `bitti`, kalırsa `kontrol kaldı`. |
| **sıra sende** | Senden bir şey beklenen görevler: izin, inceleme ya da kalan kontrol. |

## Kullanım akışı

1. Projeyi ekle, `kule.yaml` içine fazları ve görevleri yaz (ya da uygulamadan düzenle).
2. "planı başlat". Kule bağımlılığı olmayan görevleri, paralel sınırına kadar, kendi worktree'lerinde başlatır.
3. Çalışırken:
   - Bir agent izin isterse görev "sıra sende"ye düşer; uygulamadan `izin ver` / `reddet` dersin ya da terminale gidersin.
   - Bir agent işi bitirdiğini bildirirse kontrol komutu çalışır.
   - Kontrol geçerse görev biter ve aynı fazdaki sonraki görev otomatik başlar.
   - Kontrol kalırsa görev "sıra sende"ye düşer: `tekrar dene` ya da `logu aç`.
4. Pencere kapalıyken menü çubuğu ikonu sayıyı gösterir, yeni bir "sıra sende" olduğunda bildirim gelir.

## Kapsam

### Sürüm 1: izle ve bildir

- Plan dosyasını okuma, doğrulama
- Hook olaylarını toplama, durum makinesi
- Ana pencere ve menü çubuğu penceresi (salt okunur + görevi elle başlat/bitir)
- Bildirimler

### Sürüm 2: başlat ve yönet

- Worktree ve terminal oturumu açarak agent başlatma
- Zamanlayıcı: paralel sınırı, otomatik ilerleme, duraklatma
- Kontrol komutunu otomatik çalıştırma
- İzin köprüsü: uygulamadan izin verme / reddetme

### Sonra

- Plan düzenleme ekranı
- Agent bazlı görünüm (satır = agent)
- Windows ve Linux
- İngilizce arayüz, lisanslama, otomatik güncelleme

Görev planı (`tasks/`) bu sırayı izler: sürüm 1 = faz 0–4, sürüm 2 = faz 5–6, sonrası = faz 7.

Sürüm 1'de agent'ı sen başlatırsın: `kulectl run 1b` komutu görev kimliğini ortama koyup agent'ı açar, kule de o oturumu göreve bağlar.

## Kapsam dışı

- Agent'ın yerine kod yazmak ya da prompt üretmek. Prompt'ları sen yazarsın.
- Uzak makinede çalışan agent'lar. Her şey bu bilgisayarda.
- Takım özellikleri, hesap, bulut eşitleme.
- Birleştirme (merge) ve PR açma. Kule dalı ve worktree'yi hazırlar, birleştirme sende.

## Başarı ölçütü

Üç agent'ı aynı anda çalıştırırken terminal sekmelerine bakmadan şu üç soruya uygulamadan cevap alabilmek: şu an benden ne bekleniyor, her agent ne yapıyor, plan nerede.
