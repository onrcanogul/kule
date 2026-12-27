# 05 · Agent entegrasyonu

Kule agent'larla üç yoldan konuşur: hook'larla **dinler**, komut satırıyla **başlatır**, izin hook'uyla **cevap verir**.

> Bu doküman 27 Aralık 2026'da resmi dokümanlardan doğrulanan bilgilere dayanır. Hook sistemleri hızlı değişiyor; her adaptör görevinin ilk adımı ilgili sayfayı yeniden okumak ve gerçek bir oturumdan örnek yük toplamaktır.
>
> - Claude Code hooks: https://code.claude.com/docs/en/hooks
> - Codex hooks: https://developers.openai.com/codex/hooks

## 1. Ortak düzen

İki agent'ın hook sistemi aynı şekle sahip: olay adı → eşleştirici grupları → işleyiciler. İşleyici bir komuttur, olay yükü JSON olarak stdin'den gelir. İkisinde de ortak alanlar: `session_id`, `transcript_path`, `cwd`, `hook_event_name`.

Kule her iki agent'ta aynı komutu kullanır:

```
kulectl hook <agent>            # olay bildirimi: asla bloklamaz, çıktı vermez
kulectl hook <agent> --decide   # izin isteği: kararı bekler, karar JSON'unu stdout'a yazar
```

### `kulectl hook` sözleşmesi

Bu komut agent'ın her adımında çalışır; yanlış davranırsa agent'ı yavaşlatır ya da bozar. Kurallar kesindir:

1. stdin'i sonuna kadar okur.
2. Ortamdan `KULE_TASK_ID` ve `KULE_PLAN_ID` değerlerini alır, başlık olarak ekler.
3. Collector'a `POST /v1/events/<agent>` atar. Zaman aşımı 300 ms.
4. Bağlanamazsa ya da collector kabul etmezse olayı `~/.kule/spool/events.jsonl` dosyasına ekler (dosya kilidiyle). Uygulama açılışta bu dosyayı içeri alır ve boşaltır.
   Her olay rastgele bir kimlik taşır (`X-Kule-Event`, spool'da `uid`); aynı olay iki yoldan gelirse bir kez sayılır. 1 MB'ı aşan yükten önce `tool_response`, sonra `tool_input` atılır.
5. **Her durumda 0 ile çıkar ve stdout'a hiçbir şey yazmaz.** Hata olursa `~/.kule/logs/hook.log` dosyasına yazar.

`--decide` kipinde:

1. `POST /v1/permission/<agent>` atar ve cevabı bekler (varsayılan en çok 60 sn, `config.yaml` → `permission_wait`).
2. Cevap `allow` ya da `deny` ise agent'ın beklediği JSON'u stdout'a yazar.
3. Uygulama kapalıysa, süre dolarsa ya da kullanıcı "terminalde sor" derse **hiçbir şey yazmadan 0 ile çıkar**. Bu durumda agent kendi olağan izin sorusunu terminalde gösterir.

### Hook komutunun yolu

Örneklerde kısalık için `kulectl` yazıyor; ayar dosyasına tam yol yazılır: `~/.kule/bin/kulectl hook <agent>`. Bu, uygulamanın içindeki ikilinin kopyasıdır ve her açılışta tazelenir (K-24). Böylece uygulama taşınsa ya da silinse de hook'lar bozulmaz ve Codex'in güven özeti değişmez. Kule'nin açtığı oturumlarda aynı dizin `PATH`'in başındadır.

## 2. Claude Code

### Ayar dosyası

Hook'lar ayar dosyasının `hooks` anahtarında durur. Konumlar:

| Dosya | Kapsam |
|---|---|
| `~/.claude/settings.json` | tüm projeler |
| `<proje>/.claude/settings.json` | tek proje, commit edilir |
| `<proje>/.claude/settings.local.json` | tek proje, paylaşılmaz |

Kule varsayılan olarak **`.claude/settings.local.json`** dosyasına yazar: yalnızca kule'nin yönettiği projeler etkilenir, depoya bir şey girmez. Runner bir worktree açtığında aynı dosyayı worktree içine de yazar.

```json
{
  "hooks": {
    "SessionStart":     [{ "hooks": [{ "type": "command", "command": "kulectl hook claude" }] }],
    "UserPromptSubmit": [{ "hooks": [{ "type": "command", "command": "kulectl hook claude" }] }],
    "PostToolUse":      [{ "hooks": [{ "type": "command", "command": "kulectl hook claude" }] }],
    "PostToolUseFailure": [{ "hooks": [{ "type": "command", "command": "kulectl hook claude" }] }],
    "Notification":     [{ "hooks": [{ "type": "command", "command": "kulectl hook claude" }] }],
    "Stop":             [{ "hooks": [{ "type": "command", "command": "kulectl hook claude" }] }],
    "StopFailure":      [{ "hooks": [{ "type": "command", "command": "kulectl hook claude" }] }],
    "Interrupt":        [{ "hooks": [{ "type": "command", "command": "kulectl hook claude" }] }],
    "SessionEnd":       [{ "hooks": [{ "type": "command", "command": "kulectl hook claude" }] }],
    "PermissionRequest": [
      { "hooks": [{ "type": "command", "command": "kulectl hook claude --decide", "timeout": 90 }] }
    ]
  }
}
```

Bilinenler:

- Her işleyici grubunda isteğe bağlı bir `matcher` vardır (ör. `"Bash"`); araç olaylarında araç adına göre süzer.
- İşleyici türleri arasında `command` ve `http` var. HTTP hook aynı yükü POST gövdesi olarak yollar; kule `command` kullanır çünkü uygulama kapalıyken olayı biriktirebilmek gerekiyor.
- Komut hook'larının varsayılan zaman aşımı 600 sn; `SessionEnd` hook'ları toplam 1,5 sn bütçeyi paylaşır, bu yüzden `kulectl hook` hızlı olmak zorunda.
- Hook'lara `CLAUDE_PROJECT_DIR` ortam değişkeni verilir.

### Olay eşlemesi

| Claude Code olayı | Kule olayı | Not |
|---|---|---|
| `SessionStart` | `session_started` | `source` alanı: `startup`, `resume`, `clear`, `compact`, `fork` |
| `UserPromptSubmit` | `prompt_submitted` | |
| `PostToolUse`, `PostToolUseFailure` | `tool_used` | yalnızca canlılık; özet olarak `tool_name` saklanır. Komut `kulectl task done` ise `done_reported` |
| `PermissionRequest` | `permission_requested` | `--decide` kipiyle gelir; `tool_name`, `tool_input` |
| `Notification` | (türüne göre) | `permission_prompt` → `permission_requested` (köprü kapalıyken), `idle_prompt` → `turn_completed` (kaçan `Stop` telafi edilir) |
| `Stop` | `turn_completed` | `last_assistant_message` son mesajdır. `background_tasks` içinde çalışan bir alt agent varsa tur bitmemiştir, `tool_used` sayılır |
| `StopFailure`, `Interrupt` | `turn_completed` | API hatası ya da kullanıcının kesmesi; bu iki durumda `Stop` gelmez |
| `SessionEnd` | `session_ended` | `reason` `clear` ya da `resume` ise terminal açık kalır, `ignored` sayılır |

Listede olmayan olaylar (`SubagentStart`, `SubagentStop`, `PreCompact` ...) şimdilik dinlenmez. Ham yük `events.raw` içinde durduğu için sonradan eklemek kolaydır.

### Oturum listesi

Hook'lar yalnızca bağlandıktan sonra hareket eden oturumu bildirir. Boştakiler de görünsün diye kule 5 saniyede bir Claude'un kendi listesini okur (`internal/agents/claude/listing.go`):

- `claude agents --json`: açık oturumlar ve durumları (`busy`, `waiting`, `idle`). Resmi komuttur.
- `~/Library/Application Support/Claude/claude-code-sessions/*/*/local_*.json`: masaüstü uygulamasının kayıtları. Yalnızca `cliSessionId`, `title`, `cwd`, `isArchived`, `lastActivityAt` okunur. **Belgelenmemiş biçimdir**; değişirse boştaki oturumlar listeden düşer, başka bir şey bozulmaz.

- `~/.claude/projects/*/<oturum>.jsonl`: süren oturumlar hareket ettikçe, eskiler yalnızca seçilince, son 4 MB'ı okunur; son mesajlar, son araç ve oturumun görev listesi buradan gelir. Bu da belgelenmemiş biçimdir, anlaşılmayan satır atlanır.

`claude'da aç`, `claude://claude.ai/epitaxy/<local_…>` adresini açar. Kule bu dosyalara yazmaz. Yalnızca kule'ye eklenmiş projelerin oturumları alınır.

### İzin kararı

`PermissionRequest` hook'unun stdout'una yazılacak JSON:

```json
{
  "hookSpecificOutput": {
    "hookEventName": "PermissionRequest",
    "decision": { "behavior": "allow" }
  }
}
```

Reddetmek için `"behavior": "deny"` ve isteğe bağlı `"message"`. Bu olayda çıkış kodu 2 karar sayılmaz; karar yalnızca JSON ile verilir.

Giriş yükünde `tool_name`, `tool_input` ve isteğe bağlı `permission_suggestions` bulunur. Arayüzde gösterilecek tek satır buradan üretilir: `Bash` için `tool_input.command`, dosya araçları için dosya yolu.

`AskUserQuestion` ve `ExitPlanMode` araçları da `PermissionRequest` üretir ama yalnızca "izin ver" ile yanıtlanamaz (`updatedInput` ister). Köprü bunlarda beklemez, soru terminalde kalır; otomatik onay da bunlara uygulanmaz.

Plan dışı oturumların istekleri de aynı köprüden geçer; oturumun klasörü planı olan bir projenin içinde olmalıdır.

### Plan dışı oturumun turu nasıl bitti

`Stop` yalnızca turun bittiğini söyler; işin bittiğini mi, bir şey sorulduğunu mu söylemez. Tur bittikten 2 sn sonra oturumun kaydı okunur ve `state.Judge` sırayla bakar:

1. `wrap_up` çağrısındaki `ask` ya da son mesajın sonundaki soru: `asks`.
2. `wrap_up` özeti, yoksa son mesaj: kullanıcıyı bekleyen cümle `asks`, başka bir şeyi bekleyen cümle `waits`.
3. Özet yoksa ve görev listesinde açık adım varsa: `waits` (arka plandaki iş sürüyor olabilir).
4. Kalan: `done`.

2. adım Türkçe ve İngilizce kalıplara bakar, yanılabilir; bu yüzden okunduğu cümle hep yanında gösterilir. Model çağrısı yapılmaz. Codex kaydı okunmadığı için sonucu boştur.

### Otomatik onay

Her projenin bir kuralı vardır (`projects.approval`, `internal/approval`). Yalnızca `--decide` ile gelen, yani o anda cevap bekleyen isteklere uygulanır; spool'dan gelen eski istek onaylanmaz.

| Kural | Sorulmadan onaylanan |
|---|---|
| `ask` | hiçbiri (varsayılan) |
| `safe` | riskli görünmeyenler. Silme, geçmişi değiştirme, dışarı gönderme, yetki alma ve agent ayarlarına yazma sorulur; metni eksik gelen istek de sorulur |
| `all` | hepsi |

`safe` metne bakar, niyete değil: komut kendini gizleyebilir, zararsız bir komut da sorulabilir. Onaylanan istek `permission_requests` tablosuna `auto` kararıyla yazılır; yazılamazsa onaylanmaz.

### Başlatma

```
claude "<prompt>"
```

Etkileşimli oturumu ilk prompt ile açar. Görev 5b'de `claude --help` çıktısından doğrula; izin kipi ve model için bayrak gerekiyorsa `config.yaml` içindeki komut şablonuna eklenir.

## 3. Codex

### Ayar dosyası

| Dosya | Kapsam |
|---|---|
| `$CODEX_HOME/hooks.json` (varsayılan `~/.codex/hooks.json`) | kullanıcı |
| `<proje>/.codex/hooks.json` | güvenilen proje |
| `config.toml` içinde `[[hooks.<Olay>]]` | aynı şeyin satır içi hali |

Kule Codex için **kullanıcı düzeyindeki** `hooks.json` dosyasına yazar. Neden: Codex yönetilmeyen hook'ları çalıştırmadan önce inceleme ve güven onayı ister, güven hook'un özetine bağlıdır ve proje hook'ları yalnızca güvenilen proje katmanlarından yüklenir. Her worktree'de yeniden onay istememek için tek bir kullanıcı düzeyi kurulum tercih edilir.

Kurulumdan sonra kullanıcıya şunu söyle: Codex'i aç, `/hooks` yaz, kule hook'larını incele ve güven. Bu adım atlanırsa hook'lar sessizce çalışmaz; ilk kurulum ekranı bunu kontrol etmeli (bir deneme olayı gelene kadar "codex bağlantısı bekleniyor" göster).

```json
{
  "description": "kule: agent durum takibi",
  "hooks": {
    "SessionStart":      [{ "hooks": [{ "type": "command", "command": "kulectl hook codex" }] }],
    "UserPromptSubmit":  [{ "hooks": [{ "type": "command", "command": "kulectl hook codex" }] }],
    "PostToolUse":       [{ "hooks": [{ "type": "command", "command": "kulectl hook codex" }] }],
    "Stop":              [{ "hooks": [{ "type": "command", "command": "kulectl hook codex" }] }],
    "Interrupt":         [{ "hooks": [{ "type": "command", "command": "kulectl hook codex" }] }],
    "SessionEnd":        [{ "hooks": [{ "type": "command", "command": "kulectl hook codex" }] }],
    "PermissionRequest": [
      { "hooks": [{ "type": "command", "command": "kulectl hook codex --decide", "timeout": 90 }] }
    ]
  }
}
```

Bilinenler:

- Desteklenen olaylar: `SessionStart`, `SubagentStart`, `UserPromptSubmit`, `PreToolUse`, `PermissionRequest`, `PostToolUse`, `PreCompact`, `PostCompact`, `PreModelRequest`, `PostModelRequest`, `SubagentStop`, `Stop`, `Interrupt`, `SessionEnd`.
- İşleyici türleri: `command` ve `mcp_tool`.
- Yük stdin'den tek bir JSON nesnesi olarak gelir. Ortak alanlara ek olarak `model` ve tur kapsamlı olaylarda `turn_id` bulunur.
- Hook'lar varsayılan olarak açıktır; `config.toml` içinde `[features] hooks = false` ile kapatılabilir.
- Kullanıcı düzeyinde olduğu için kule dışındaki Codex oturumları da olay yollar. `KULE_TASK_ID` yoksa ve `cwd` bilinen bir projeye düşmüyorsa collector olayı "eşlenmemiş" olarak saklar, arayüzde ana listeyi kirletmez.

### Olay eşlemesi

| Codex olayı | Kule olayı |
|---|---|
| `SessionStart` | `session_started` |
| `UserPromptSubmit` | `prompt_submitted` |
| `PostToolUse` | `tool_used` |
| `PermissionRequest` | `permission_requested` |
| `Stop`, `Interrupt` | `turn_completed` |
| `SessionEnd` | `session_ended` |

### İzin kararı

Claude Code ile aynı şekil: `hookSpecificOutput.decision.behavior` değeri `"allow"` ya da `"deny"` (ret için isteğe bağlı `message`). Eşleşen hook'lardan biri reddederse ret geçerli olur; hiçbiri karar vermezse olağan onay sorusu çıkar.

Kule karar beklerken Codex terminalde `Running hooks` yazar, soruyu ancak hook bitince gösterir (0.180.0). Terminalden cevaplamak isteyen `terminalde sor` der ya da sürenin dolmasını bekler. İzin ver ve reddet gerçek Codex ile sınandı; ret terminalde `Blocked by hook: kule üzerinden reddedildi` olarak görünür. Yama isteklerinde (`apply_patch`) komut yerine dokunulan dosyalar gösterilir.

### Başlatma

```
codex --no-daemon "<prompt>"
```

`--no-daemon` şart: Codex etkileşimli oturumları ortak bir arka plan sunucusunda çalıştırır ve hook'lar o sunucunun ortamını görür. Sunucuyu ilk açan oturum `KULE_TASK_ID=1a` ile geldiyse sonraki her oturumun hook'u da `1a` der (0.180.0'da ölçüldü). Bu yüzden eşlemede worktree yolu ortam değişkeninden önce gelir (`docs/04`).

## 4. Oturum başlatma (runner, sürüm 2)

Bir görev başlatılırken sırayla:

1. **Worktree:** `git worktree add <proje>/.kule/worktrees/<görev> -b task/<görev>-<kısa-ad> <taban>`. Taban, bağlı olunan görevin dalıdır; bağımlılık yoksa projenin ana dalı. Birden fazla bağımlılık varsa ilki taban alınır ve arayüzde "diğer bağımlılıkları kendin birleştir" uyarısı gösterilir.
2. **Hook ayarı:** Claude Code için worktree içine `.claude/settings.local.json` yazılır; projede aynı dosya varsa önce o kopyalanır, izin kuralların worktree'de de geçerli olsun. Codex'in hook'u kullanıcı düzeyindedir; kurulu değilse görev başlatılmaz ve nasıl kurulacağı söylenir.
3. **Prompt:** görevin prompt'una sabit bir son ek eklenir:

   ```
   ---
   Bu görev kule tarafından yönetiliyor (görev: 2b).
   Bu dizin göreve ait ayrı bir git worktree, dal: task/2b-stok. Bitirmeden önce işini bu dalda commit et.
   İş tamamen bittiğinde ve kontrol komutu sende geçtiğinde şunu çalıştır: kulectl task done
   Bir şeye takılırsan dur ve soruyu yaz; "kulectl task done" çalıştırma.
   Kontrol komutu: go test ./internal/stock/...
   ```

4. **Oturum:** `tmux new-session -d -s kule-<plan>-<görev>-<no> -c <worktree> -e KULE_TASK_ID=<görev> -e KULE_PLAN_ID=<plan> -- <agent komutu>`.
   tmux 3.2 ya da üstü gerekir (`-e`). Komut kabuktan geçmez. `PATH` `-e` ile değil `/usr/bin/env PATH=...` ile verilir; tmux yeni oturumda `PATH` için her zaman çağıranınkini kullanıyor. `PATH`, kullanıcının oturum kabuğundan alınır; Finder'dan açılan uygulama Homebrew'u göremez.
   Oturum bir saniyeye kalmadan kapanırsa başlatma başarısız sayılır; o adıma kadar yapılanlar geri alınır.
5. İlk `SessionStart` olayı geldiğinde agent'ın oturum kimliği göreve bağlanır.

`kulectl task done`, `POST /v1/tasks/done` isteği yollar. Görev önce çalışma dizininden, sonra `KULE_TASK_ID`'den bulunur; bulunamazsa komut 1 ile çıkar. Kule kapalıysa bildirim spool'da bekler.

Eylemler:

| Eylem | Ne yapar |
|---|---|
| terminale git | `config.yaml` içindeki `terminal` uygulamasında `tmux attach` açar. `Terminal`, `iTerm`, `Ghostty`, `Alacritty`, `kitty`, `WezTerm` tanınır; başka bir ad `open -a <ad>` ile, `{command}` içeren bir değer komut şablonu olarak çalışır |
| durdur | `tmux kill-session`; worktree ve dal kalır |
| tekrar dene | Aynı oturuma `tmux send-keys` ile "kontrol kaldı, çıktı şu: ..." mesajını yollar; oturum kapanmışsa yenisini açar |
| diff'i aç | Görev dalının tabandan farkını, commit edilmemiş işle birlikte uygulama içinde gösterir. Worktree'siz (kule dışında açılmış) görevde projenin commit edilmemiş değişiklikleri |
| agent değiştir | Başlamamış görevde sıradaki agent'a geçer. Yalnızca kule'nin veritabanında tutulur, `kule.yaml` değişmez |
| kontrolü çalıştır | Kontrol komutunu worktree içinde `sh -c` ile çalıştırır, çıktıyı `.kule/verify/` altına yazar |

Sürüm 1'de runner yoktur; aynı eşlemeyi sağlayan basit komut:

```
kulectl run 2b            # KULE_TASK_ID=2b ile görevin agent'ını bulunduğun dizinde açar
kulectl run 2b -- codex   # agent'ı elle seç
```

## 5. Doğrulanacaklar

Bu noktalar dokümanlardan kesinleştirilemedi; ilgili görevde gerçek oturumla sına ve sonucu buraya yaz:

- [x] Hook komutları agent sürecinin ortam değişkenlerini (`KULE_TASK_ID`) devralıyor mu? Claude Code 2.1.357: evet. Codex 0.180.0: yalnızca `--no-daemon` ve `exec` ile; ortak sunucuda ilk oturumun değeri görünür. (3b, 3c)
- [x] `Stop` yükünde agent'ın son mesajı iki agent'ta da `last_assistant_message` alanında geliyor; transcript okunmuyor. (3b, 3c)
- [x] `PermissionRequest` hook'u karar beklerken terminal ne gösteriyor? Claude Code 2.1.357: olağan soru hook'la **aynı anda** ekranda; kullanıcı iki yerden de cevaplayabilir. Terminalden cevap verilince hook süreci `SIGTERM` alır, kule bağlantının kopmasından bunu anlar. Hook boş çıkarsa soru yerinde kalır. Kule'den ret gelince agent `Reason: kule üzerinden reddedildi` görür ve tur sürer. (6a)
- [x] Projenin klasör güveni worktree'lere de geçiyor: güvenilen bir projenin `.kule/worktrees/` altındaki worktree'sinde Claude Code güven sorusu sormadı. (6a)
- [x] Claude Code'da `"async": true` hook'u arka planda çalıştırır. Kule kullanmıyor: olayların sırası bozulabilir ve `kulectl hook` zaten birkaç milisaniye sürüyor. (3b)
- [x] `claude` ve `codex` etkileşimli kipte ilk prompt'u konumsal argüman olarak alıyor. Codex 0.180.0'da sınandı; Claude Code için `claude --help` (`claude [options] [command] [prompt]`). (3f)
- [x] Codex'te kullanıcı düzeyi hook güveni bir kez verilince worktree'lerde de geçerli. Güven, dosya yolu + olay + hook özetiyle `config.toml` içinde saklanıyor; hook komutu değişirse yeniden sorulur. Ayrıca klasör güveni var: ana depoya verilen güven worktree'leri kapsıyor. (3c)

Örnek yükler `testdata/hooks/` altında. Claude Code yükleri gerçek `claude -p` oturumundan; `notification_*`, `stop_failure` ve `interrupt` resmi dokümandaki örneklerden. Codex yükleri gerçek `codex exec` 0.180.0 ikilisinden, yerel sahte bir model sunucusuyla alındı (bu makinedeki Codex girişi geçersizdi); `interrupt` dokümandan.

Sınanmayan: gerçek Claude Code oturumunda kule üzerinden **izin verme**; izin onayı kullanıcıya ait olduğu için denemelerde yalnızca ret ve `Esc` kullanıldı. `idle_prompt` ve `Interrupt` olayları yalnızca dokümandaki örneklerle test edildi.
