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
4. Bağlanamazsa olayı `~/.kule/spool/events.jsonl` dosyasına ekler (dosya kilidiyle). Uygulama açılışta bu dosyayı içeri alır ve boşaltır.
5. **Her durumda 0 ile çıkar ve stdout'a hiçbir şey yazmaz.** Hata olursa `~/.kule/logs/hook.log` dosyasına yazar.

`--decide` kipinde:

1. `POST /v1/permission/<agent>` atar ve cevabı bekler (varsayılan en çok 60 sn, `config.yaml` → `permission_wait`).
2. Cevap `allow` ya da `deny` ise agent'ın beklediği JSON'u stdout'a yazar.
3. Uygulama kapalıysa, süre dolarsa ya da kullanıcı "terminalde sor" derse **hiçbir şey yazmadan 0 ile çıkar**. Bu durumda agent kendi olağan izin sorusunu terminalde gösterir.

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
    "Notification":     [{ "hooks": [{ "type": "command", "command": "kulectl hook claude" }] }],
    "Stop":             [{ "hooks": [{ "type": "command", "command": "kulectl hook claude" }] }],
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
| `PostToolUse` | `tool_used` | yalnızca canlılık; özet olarak `tool_name` saklanır |
| `PermissionRequest` | `permission_requested` | `--decide` kipiyle gelir; `tool_name`, `tool_input` |
| `Notification` | (türüne göre) | `permission_prompt` → `permission_requested` (köprü kapalıyken), `idle_prompt` → canlılık notu |
| `Stop` | `turn_completed` | |
| `SessionEnd` | `session_ended` | |

Listede olmayan olaylar (`SubagentStart`, `SubagentStop`, `StopFailure`, `PreCompact` ...) şimdilik dinlenmez. Ham yük `events.raw` içinde durduğu için sonradan eklemek kolaydır.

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
| `Stop` | `turn_completed` |
| `SessionEnd` | `session_ended` |

### İzin kararı

Claude Code ile aynı şekil: `hookSpecificOutput.decision.behavior` değeri `"allow"` ya da `"deny"` (ret için isteğe bağlı `message`). Eşleşen hook'lardan biri reddederse ret geçerli olur; hiçbiri karar vermezse olağan onay sorusu çıkar.

### Başlatma

```
codex "<prompt>"
```

Görev 5b'de `codex --help` çıktısından doğrula.

## 4. Oturum başlatma (runner, sürüm 2)

Bir görev başlatılırken sırayla:

1. **Worktree:** `git worktree add <proje>/.kule/worktrees/<görev> -b task/<görev>-<kısa-ad> <taban>`. Taban, bağlı olunan görevin dalıdır; bağımlılık yoksa projenin ana dalı. Birden fazla bağımlılık varsa ilki taban alınır ve arayüzde "diğer bağımlılıkları kendin birleştir" uyarısı gösterilir.
2. **Hook ayarı:** Claude Code için worktree içine `.claude/settings.local.json` yazılır.
3. **Prompt:** görevin prompt'una sabit bir son ek eklenir:

   ```
   ---
   Bu görev kule tarafından yönetiliyor (görev: 2b).
   İş tamamen bittiğinde ve kontrol komutu sende geçtiğinde şunu çalıştır: kulectl task done
   Bir şeye takılırsan dur ve soruyu yaz; "kulectl task done" çalıştırma.
   Kontrol komutu: go test ./internal/stock/...
   ```

4. **Oturum:** `tmux new-session -d -s kule-<plan>-<görev> -c <worktree> -e KULE_TASK_ID=<görev> -e KULE_PLAN_ID=<plan> -- <agent komutu>`.
5. İlk `SessionStart` olayı geldiğinde agent'ın oturum kimliği göreve bağlanır.

Eylemler:

| Eylem | Ne yapar |
|---|---|
| terminale git | Terminal uygulamasında `tmux attach -t kule-<plan>-<görev>` açar |
| durdur | `tmux kill-session`; worktree ve dal kalır |
| tekrar dene | Aynı oturuma `tmux send-keys` ile "kontrol kaldı, çıktı şu: ..." mesajını yollar; oturum kapanmışsa yenisini açar |
| diff'i aç | `git diff <taban>...<dal>` çıktısını uygulama içinde gösterir |
| kontrolü çalıştır | Kontrol komutunu worktree içinde `sh -c` ile çalıştırır, çıktıyı `.kule/verify/` altına yazar |

Sürüm 1'de runner yoktur; aynı eşlemeyi sağlayan basit komut:

```
kulectl run 2b            # KULE_TASK_ID=2b ile görevin agent'ını bulunduğun dizinde açar
kulectl run 2b -- codex   # agent'ı elle seç
```

## 5. Doğrulanacaklar

Bu noktalar dokümanlardan kesinleştirilemedi; ilgili görevde gerçek oturumla sına ve sonucu buraya yaz:

- [ ] Hook komutları agent sürecinin ortam değişkenlerini (`KULE_TASK_ID`) devralıyor mu? Devralmıyorsa eşleme `cwd` üzerinden yapılır (worktree yolu göreve özgüdür). (3d)
- [ ] Claude Code `Stop` yükünde agent'ın son mesajı alan olarak geliyor mu, yoksa `transcript_path` dosyasından mı okunmalı? (3b)
- [ ] `PermissionRequest` hook'u karar vermeden (boş çıktı, 0) çıktığında terminalde olağan soru hemen görünüyor mu? Bekleme süresince terminal ne gösteriyor? (6a)
- [ ] Claude Code'da olay bildirimi hook'larını agent'ı bekletmeden çalıştırmanın (`async`) güncel yazımı. (3d)
- [ ] `claude` ve `codex` komutlarının etkileşimli kipte ilk prompt'u konumsal argüman olarak aldığı. (5b)
- [ ] Codex'te kullanıcı düzeyi hook güveninin bir kez verilince tüm dizinlerde geçerli olduğu. (3c)
