# 04 · Durum makinesi

## Durumlar

| Durum | Anlamı | Arayüzde | Yuva tutar mı |
|---|---|---|---|
| `blocked` | Bağlı olduğu görev bitmedi | sırada | hayır |
| `ready` | Başlatılabilir, plan duraklatılmış ya da otomatik ilerleme kapalı | hazır | hayır |
| `queued` | Başlatılabilir ama boş yuva yok | yuva bekliyor | hayır |
| `running` | Agent çalışıyor | çalışıyor | evet |
| `waiting` | Agent senden bir şey bekliyor | izin bekliyor / cevap bekliyor | evet |
| `verifying` | Kontrol komutu çalışıyor | kontrol ediliyor | evet |
| `review` | Agent bitirdi, kontrol senin elinde | kontrol sende | hayır |
| `failed` | Kontrol kaldı | kontrol kaldı | hayır |
| `done` | Bitti | bitti | hayır |

"Sıra sende" = `waiting`, `review`, `failed`.

`stale` bir durum değil, bayraktır: `running` iken son olaydan bu yana `stale_after` (varsayılan 10 dk) geçtiyse `true` olur.

## Normalize edilmiş olaylar

Adaptörler agent'a özgü hook yükünü bu türlere çevirir (`events.kind`):

| Olay | Kaynak |
|---|---|
| `session_started` | Agent oturumu açıldı |
| `prompt_submitted` | Kullanıcı ya da kule bir prompt gönderdi |
| `tool_used` | Agent bir araç çalıştırdı (yalnızca canlılık işareti) |
| `permission_requested` | Agent izin istiyor |
| `permission_resolved` | İzin verildi ya da reddedildi |
| `turn_completed` | Agent'ın turu bitti |
| `done_reported` | Agent `kulectl task done` çağırdı |
| `session_ended` | Oturum kapandı |
| `verify_started` / `verify_passed` / `verify_failed` | Kontrol komutu |
| `user_action` | Arayüzden eylem: `start`, `retry`, `mark_done`, `stop`, `rerun` |
| `deps_satisfied` | Bağlı olunan tüm görevler `done` oldu |

Hook karşılıkları `docs/05` içinde.

## Geçişler

```mermaid
stateDiagram-v2
    [*] --> blocked
    blocked --> ready: deps_satisfied
    ready --> queued: zamanlayıcı seçti, yuva yok
    ready --> running: session_started
    queued --> running: session_started
    running --> waiting: permission_requested
    waiting --> running: permission_resolved / prompt_submitted
    running --> waiting: turn_completed (done_reported yok)
    running --> verifying: done_reported (auto_verify açık, verify var)
    running --> review: done_reported (auto_verify kapalı ya da verify yok)
    verifying --> done: verify_passed
    verifying --> failed: verify_failed
    review --> verifying: user_action runVerify
    review --> done: user_action mark_done
    failed --> running: user_action retry
    failed --> done: user_action mark_done
    done --> running: user_action rerun
    done --> [*]
```

Tablo hali (testler bu tablodan yazılır):

| Şu an | Olay | Koşul | Sonraki | `status_reason` | Etki |
|---|---|---|---|---|---|
| `blocked` | `deps_satisfied` | | `ready` | | `Schedule` |
| `ready`, `queued` | `session_started` | | `running` | | |
| `ready` | `user_action start` | | `ready` | | `Launch` |
| `running` | `tool_used` | | `running` | | (yalnızca `last_event_at`) |
| `running` | `permission_requested` | | `waiting` | `permission` | `Notify` |
| `waiting` | `permission_resolved` | | `running` | | |
| `waiting` | `prompt_submitted` | | `running` | | |
| `running` | `turn_completed` | bu turda `done_reported` yok | `waiting` | `turn_ended` | `Notify` |
| `running` | `done_reported` | `auto_verify` ve `verify` var | `verifying` | | `RunVerify` |
| `running` | `done_reported` | aksi halde | `review` | | `Notify` |
| `verifying` | `verify_passed` | | `done` | | `UnblockDependents`, `Schedule` |
| `verifying` | `verify_failed` | | `failed` | `verify_failed` | `Notify` |
| `review` | `user_action runVerify` | | `verifying` | | `RunVerify` |
| `review`, `failed` | `user_action mark_done` | | `done` | | `UnblockDependents`, `Schedule` |
| `failed` | `user_action retry` | | `running` | | `SendPrompt(kontrol çıktısı)` |
| herhangi | `session_ended` | durum `running` ya da `waiting` | `waiting` | `session_closed` | `Notify` |
| herhangi | `user_action stop` | yuva tutan durum | `ready` | | `KillSession`, `Schedule` |
| `done` | `user_action rerun` | | `running` | | `Launch` |

Tabloda olmayan (durum, olay) çiftleri durumu değiştirmez; olay yine de kaydedilir.

### Neden `turn_completed` tek başına "bitti" değil

Agent'ın turu, iş bittiği için de biter, soru sorduğu için de. İkisini ayırmanın güvenilir yolu agent'ın açıkça bildirmesidir: kule her prompt'un sonuna "iş tamamen bitince `kulectl task done` çalıştır" talimatını ekler. Bildirim gelmeden biten tur "agent durdu, cevap bekliyor" sayılır ve sıra sende'ye düşer.

Sürüm 1'de (runner yokken) bu talimatı sen eklemezsen her biten tur `waiting / turn_ended` olur; oradan `kontrolü çalıştır` ya da `bitti say` ile ilerlersin.

## Zamanlayıcı kuralları (sürüm 2)

Zamanlayıcı her `Schedule` etkisinde ve her ayar değişikliğinde çalışır:

1. Plan `paused` ise hiçbir şey başlatma.
2. `ready` görevleri sırala: faz sırası, sonra faz içi sıra.
3. Boş yuva = `max_parallel` − (yuva tutan görev sayısı).
4. `auto_advance` açıksa boş yuva kadar görevi başlat (`Launch`); kalanları `queued` yap.
5. `auto_advance` kapalıysa hiçbirini başlatma; `ready` kalırlar ve arayüzde `şimdi başlat` çıkar.

Kurallar:

- `max_parallel` düşürüldüğünde çalışan oturumlar durdurulmaz; yalnızca yeni başlatma yapılmaz.
- Duraklatma çalışan agent'ları durdurmaz; yalnızca yeni görev başlatmaz. Arayüzde bunu söyleyen bir satır olmalı.
- Bir görev `failed` olduğunda ona bağlı görevler `blocked` kalır. Başka fazlar etkilenmez.

## Oturum ile görevi eşleme

Bir hook olayı geldiğinde hangi göreve ait olduğu şu sırayla bulunur:

1. `X-Kule-Task` başlığı (hook komutu `KULE_TASK_ID` ortam değişkeninden okur).
2. Agent oturum kimliği daha önce bir görevle eşlenmişse o görev.
3. Olaydaki `cwd`, bir görevin worktree yolunun içindeyse o görev.
4. Hiçbiri tutmazsa olay görevsiz kaydedilir ve arayüzde "eşlenmemiş oturum" olarak görünür.

## Yeniden oynatma

`events` tablosu baştan sona `Reduce` fonksiyonundan geçirildiğinde `tasks.status` değerlerinin aynısı çıkmalıdır. Bu, durum makinesi değiştiğinde eski verinin yeni kurallarla yeniden hesaplanmasını sağlar ve hata ayıklamayı kolaylaştırır.
