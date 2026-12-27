package i18n

// turkish translates the English texts of the Go side. A test makes sure that
// every text has an entry and that the entries take the same arguments.
var turkish = map[string]string{
	"config.yaml: unknown language %q (%s)": "config.yaml: language %q tanınmıyor (%s)",
	"unknown language: %s":                  "bilinmeyen dil: %s",
	"agent name missing":                    "agent adı yok",
	"%s: invalid JSON (%d bytes)":           "%s: geçersiz JSON (%d bayt)",
	"unknown agent: %s":                     "tanınmayan agent: %s",
	"event lost: %w":                        "olay kayboldu: %w",
	"only this agent (claude, codex)":       "yalnızca bu agent (claude, codex)",
	"project or user (default: project for claude, user for codex)": "project ya da user (varsayılan: claude için project, codex için user)",
	"invalid scope: %s (project, user)\n":                           "geçersiz kapsam: %s (project, user)\n",
	"unknown agent: %s (%s)\n":                                      "bilinmeyen agent: %s (%s)\n",
	"%s: hooks already installed (%s)\n":                            "%s: hook'lar zaten kurulu (%s)\n",
	"%s: no kule hooks there (%s)\n":                                "%s: kule hook'u yok (%s)\n",
	"%s: hooks installed (%s)\n":                                    "%s: hook'lar kuruldu (%s)\n",
	"%s: hooks removed (%s)\n":                                      "%s: hook'lar kaldırıldı (%s)\n",
	"  backup: %s\n":                                                "  yedek: %s\n",
	"  now open codex, type /hooks and trust the hooks of kule; they do not run otherwise": "  şimdi codex'i aç, /hooks yaz ve kule hook'larına güven; yoksa çalışmazlar",
	"usage: kulectl plan validate [path]":                                                  "kullanım: kulectl plan validate [yol]",
	"usage: kulectl task done":                                                             "kullanım: kulectl task done",
	`unknown command: %s

%s`: `bilinmeyen komut: %s

%s`,
	"plan is valid: %d tasks, longest chain %d (%s)\n": "plan geçerli: %d görev, en uzun zincir %d (%s)\n",
	"%d tasks replayed, %d differences\n":              "%d görev oynatıldı, %d fark\n",
	"event %d: %w":                                     "olay %d: %w",
	"%s %s: recorded %s/%s, replayed %s/%s\n":          "%s %s: kayıtlı %s/%s, oynatılan %s/%s\n",
	"the plan has no task %s (%s)":                     "planda %s görevi yok (%s)",
	"kule has never run: there is no database":         "kule henüz hiç çalışmamış: veritabanı yok",
	"no project has been added to kule":                "kule'ye eklenmiş proje yok",
	"no plan is loaded for %s":                         "%s için yüklenmiş plan yok",
	"%s: %d/%d tasks done, %d/%d agents working\n\n":   "%s: %d/%d görev bitti, %d/%d agent çalışıyor\n\n",
	"this folder belongs to no task. run it in the folder of a task or with KULE_TASK_ID": "bu dizin hiçbir göreve ait değil. görev dizininde ya da KULE_TASK_ID ile çalıştır",
	"reported": "bildirildi",
	"kule cannot be reached right now, the report will be read later":  "kule'ye şu an ulaşılamıyor, bildirim sonra işlenecek",
	"kule could not be reached: %w":                                    "kule'ye ulaşılamadı: %w",
	"the file could not be opened: %s":                                 "dosya açılamadı: %s",
	"is in use":                                                        "kullanımda",
	"port %d %w":                                                       "%d portu %w",
	"config.yaml could not be read: %w":                                "config.yaml okunamadı: %w",
	"config.yaml: port must be between 1024 and 65535: %d":             "config.yaml: port 1024 ile 65535 arasında olmalı: %d",
	"config.yaml: unknown notifications %q (all, attention_only, off)": "config.yaml: notifications %q tanınmıyor (all, attention_only, off)",
	"config.yaml: permission_bridge must be on or off: %q":             "config.yaml: permission_bridge on ya da off olmalı: %q",
	"config.yaml: %s must be a duration (such as 10m): %q":             "config.yaml: %s süre olmalı (ör. 10m): %q",
	"%s already exists and was left alone":                             "%s zaten var, dokunulmadı",
	"not possible for this task right now":                             "bu görevde şu an yapılamaz",
	"this task has no check command":                                   "bu görevin kontrol komutu yok",
	"this task was opened outside kule. give the output to the agent there or mark it as done": "bu görev kule dışında açılmış. çıktıyı oradaki agent'a ver ya da bitti say",
	"this session was opened outside kule, look at its own terminal":                           "bu oturum kule dışında açılmış, kendi terminaline bak",
	"the agent of a started task cannot be changed":                                            "başlamış görevin agent'ı değişmez",
	"unknown action":                     "bilinmeyen eylem",
	"this action is shown in the window": "bu eylem pencerede gösterilir",
	"no check has run for this task yet": "bu görevde henüz kontrol çalışmadı",
	"already listening":                  "bağlantı zaten açık",
	"no free port between %d and %d":     "%d ile %d arasında boş port yok",
	"add a project first: the hook goes into the settings file of the project":  "önce bir proje ekle: hook projenin kendi ayar dosyasına yazılır",
	"this session is not in the claude app":                                     "bu oturum claude uygulamasında yok",
	"unknown approval mode: %s":                                                 "bilinmeyen onay seçeneği: %s",
	"this request is no longer open here, answer it in the window of the agent": "bu istek artık beklemiyor, agent'ın kendi penceresinden cevapla",
	"the plan has changed. choose what happens to the finished tasks first":     "plan değişti. önce biten görevlerin ne olacağını seç",
	"invalid choice: %s":        "geçersiz seçim: %s",
	"%s could not be reset: %w": "%s sıfırlanamadı: %w",
	"%s is not a git repository. kule needs git because every task runs on a branch of its own": "%s bir git deposu değil. kule her görevi ayrı dalda yürüttüğü için git gerekiyor",
	"no project is open":                                    "açık proje yok",
	"the example plan could not be written: %w":             "örnek plan yazılamadı: %w",
	"%s not found":                                          "%s bulunamadı",
	"stop the open tasks first: %s":                         "önce açık görevleri durdur: %s",
	"the project is not in the list":                        "proje listede yok",
	"no plan is loaded":                                     "yüklü plan yok",
	"the number of agents at once must be between 1 and %d": "aynı anda çalışan agent sayısı 1 ile %d arasında olmalı",
	"invalid plan state: %s":                                "geçersiz plan durumu: %s",
	"the plan has no task %s":                               "planda %s görevi yok",
	"approve the check commands of the plan first":          "önce plandaki kontrol komutlarını onayla",
	"the commands have just changed, look at them again":    "komutlar az önce değişti, yeniden bak",
	"%s could not be read and was left alone: %w":           "%s okunamadı, dosyaya dokunulmadı: %w",
	"the file has extra content at the end":                 "dosyada fazladan içerik var",
	"a JSON object was expected":                            "JSON nesnesi bekleniyordu",
	"the plan could not be read: %w":                        "plan okunamadı: %w",
	"the file is empty":                                     "dosya boş",
	"yaml could not be read: %s":                            "yaml okunamadı: %s",
	"%q must be text":                                       "%q metin olmalı",
	"%q must be true or false":                              "%q true ya da false olmalı",
	"%q must be a list":                                     "%q liste olmalı",
	"unknown agent %q (%s)":                                 "agent %q tanınmıyor (%s)",
	"the plan must be a mapping (version, name, phases)":    "plan bir eşleme olmalı (version, name, phases)",
	"plan version %q is not supported (1)":                  "plan sürümü %q desteklenmiyor (1)",
	`the plan has no "name"`:                                `planda "name" yok`,
	`"max_parallel" must be between 1 and %d`:               `"max_parallel" 1 ile %d arasında olmalı`,
	`the task has no "prompt"`:                              `görevde "prompt" yok`,
	`the task has no "title"`:                               `görevde "title" yok`,
	"the plan has no tasks":                                 "planda görev yok",
	`unknown task in "needs": %q`:                           `"needs" içinde tanımsız görev: %q`,
	"cycle: %s":                                             "döngü: %s",
	"is not installed":                                      "kurulu değil",
	"%s is not connected to kule. connect it under connections (top right) or run: kulectl install-hooks --agent %s": "%s kule'ye bağlı değil. bağlantılar penceresinden bağla (sağ üst) ya da: kulectl install-hooks --agent %s",
	"the base branch in kule.yaml was not found: %s":                                                                 "kule.yaml içindeki başlangıç dalı bulunamadı: %s",
	"%s closed as soon as it opened. to see why, run this in a terminal: %s":                                         "%s açılır açılmaz kapandı. nedenini görmek için terminalde çalıştır: %s",
	"tmux is not installed. to install it: brew install tmux":                                                        "tmux kurulu değil. kurmak için: brew install tmux",
	"tmux %s is too old, %d.%d or newer is needed. to upgrade it: brew upgrade tmux":                                 "tmux %s çok eski, en az %d.%d gerekiyor. yükseltmek için: brew upgrade tmux",
	"the prompt is too long (%d bytes). move the details to a file in the repository and point the prompt to it":     "prompt çok uzun (%d bayt). ayrıntıyı depodaki bir dosyaya taşıyıp prompt'ta o dosyayı göster",
	"the task has no open session":                 "görevin açık oturumu yok",
	"the check of this task is already running":    "bu görevin kontrolü zaten çalışıyor",
	"the check was stopped":                        "kontrol durduruldu",
	"%d tests failed":                              "%d test kırık",
	"exit code %d":                                 "çıkış kodu %d",
	"the worktree has uncommitted work":            "worktree içinde commit edilmemiş iş var",
	"the base branch has no commit: %s":            "taban dalında commit yok: %s",
	"the main branch of the project was not found": "projenin ana dalı bulunamadı",
	"record not found":                             "kayıt bulunamadı",
	"the database could not be opened: %w":         "veritabanı açılamadı: %w",
	`usage: kulectl <command>

  hook <agent>       pass a hook event of an agent on to kule
  run <task>         open the agent of a task in the current folder
  status             print the state of the plan
  plan validate      check kule.yaml
  install-hooks      install the hooks of the agents
  uninstall-hooks    remove the hooks kule added
  replay             replay the recorded events and compare the result
  task done          report that the task is done
  --version          print the version
`: `kullanım: kulectl <komut>

  hook <agent>       agent hook olayını kule'ye iletir
  run <görev>        görevin agent'ını bulunduğun dizinde açar
  status             planın durumunu yazar
  plan validate      kule.yaml dosyasını denetler
  install-hooks      agent hook'larını kurar
  uninstall-hooks    kule'nin eklediği hook'ları kaldırır
  replay             kayıtlı olayları baştan oynatıp durumla karşılaştırır
  task done          görevin bittiğini bildirir
  --version          sürümü yazar
`,
	`usage: kulectl replay

Runs the recorded events through the state machine from the beginning and
compares the result with the current state of the tasks. Changes nothing.
`: `kullanım: kulectl replay

Kayıtlı olayları durum makinesinden baştan geçirir ve sonucu görevlerin
şu anki durumuyla karşılaştırır. Hiçbir şeyi değiştirmez.
`,
	`usage: kulectl run <task> [-- command...]

Opens the agent of the task in the current folder with the prompt of the task.
A command after "--" is run as it is instead.
`: `kullanım: kulectl run <görev> [-- komut...]

Görevin agent'ını bulunduğun dizinde, görevin prompt'uyla açar. "--" sonrasında
bir komut verirsen onu olduğu gibi çalıştırır.
`,
	`usage: kulectl status

Prints the plan of the project in the current folder, or of the project that
was opened last.
`: `kullanım: kulectl status

Bulunduğun dizindeki projenin (yoksa son açılan projenin) plan durumunu yazar.
`,
	`put "--" before the command: kulectl run %s -- codex`: `komut "--" ile ayrılmalı: kulectl run %s -- codex`,
	"denied in kule":                         "kule üzerinden reddedildi",
	"up next":                                "sırada",
	"ready":                                  "hazır",
	"waiting for a slot":                     "yuva bekliyor",
	"working":                                "çalışıyor",
	"needs an answer":                        "cevap bekliyor",
	"checking":                               "kontrol ediliyor",
	"your review":                            "kontrol sende",
	"check failed":                           "kontrol kaldı",
	"done":                                   "bitti",
	"needs permission":                       "izin bekliyor",
	"starts after %s":                        "%s bitince başlar",
	"pick the git repository of the project": "projenin git deposunu seç",
	"add":                                    "ekle",
	"open window":                            "pencereyi aç",
	"quit kule":                              "kule'den çık",
	"(the rest is not shown)":                "(kalanı gösterilmiyor)",
	"%s is done, your review":                "%s bitti, kontrol sende",
	"%s: check failed":                       "%s kontrol kaldı",
	"%s needs permission":                    "%s izin bekliyor",
	"%s needs an answer":                     "%s cevap bekliyor",
	"the %s session closed":                  "%s oturumu kapandı",
	"%s opened but has not reported, look at its terminal": "%s açıldı ama haber vermedi, terminaline bak",
	"%s stopped and waits for your answer":                 "%s durdu, cevabını bekliyor",
	"%s is done":                                           "%s bitti",
	"%s waits for your answer":                             "%s cevabını bekliyor",
	"%s has been silent for %d minutes":                    "%s %d dakikadır sessiz",
	"The check command failed. Find the problem, fix it and report again when you are done: kulectl task done": "Kontrol komutu geçmedi. Sorunu bul, düzelt ve işin bitince yeniden bildir: kulectl task done",
	`Command: %s
End of the output:
%s`: `Komut: %s
Çıktının sonu:
%s`,
	"%s could not start":               "%s başlatılamadı",
	"could not run: %s":                "çalıştırılamadı: %s",
	"the session was closed":           "oturum kapanmış",
	"the session closed while opening": "oturum açılırken kapandı",
	"task":                             "görev",
	"phase":                            "faz",
	`%s without an "id"`:               `%s için "id" yok`,
	"%s id %q may only have letters, digits, dots, dashes and underscores":                                                        "%s kimliği %q yalnızca harf, rakam, nokta, tire ve alt çizgi içerebilir",
	"%s id %q is already used on line %d":                                                                                         "%s kimliği %q daha önce %d. satırda kullanılmış",
	"This task was started before. Look at the changes in this folder and at the git history first, then carry on from there.":    "Bu görev daha önce başlatıldı. Önce bu dizindeki değişikliklere ve git geçmişine bak, kaldığı yerden devam et.",
	"This task is managed by kule (task: %s).":                                                                                    "Bu görev kule tarafından yönetiliyor (görev: %s).",
	"This folder is a git worktree of its own for the task, on the branch %s. Commit your work to this branch before you finish.": "Bu dizin göreve ait ayrı bir git worktree, dal: %s. Bitirmeden önce işini bu dalda commit et.",
	"When the work is completely done, run this on its own: kulectl task done":                                                    "İş tamamen bittiğinde şunu tek başına çalıştır: kulectl task done",
	"When the work is completely done and the check command passes for you, run this on its own: kulectl task done":               "İş tamamen bittiğinde ve kontrol komutu sende geçtiğinde şunu tek başına çalıştır: kulectl task done",
	`If you get stuck, stop and write down your question; do not run "kulectl task done".`:                                        `Bir şeye takılırsan dur ve soruyu yaz; "kulectl task done" çalıştırma.`,
	"Check command: %s":                              "Kontrol komutu: %s",
	"timed out (%s)":                                 "zaman aşımı (%s)",
	"%d min":                                         "%d dk",
	"%d s":                                           "%d sn",
	"passed":                                         "geçti",
	"the build failed":                               "derlenmedi",
	"1 test failed":                                  "1 test kırık",
	"files not added to git:":                        "git'e eklenmemiş dosyalar:",
	"write what you want done first":                 "önce ne yapılmasını istediğini yaz",
	"kule.yaml has errors, fix them first":           "kule.yaml hatalı, önce onu düzelt",
	"a proposal is already being written":            "zaten bir öneri hazırlanıyor",
	"claude did not answer within %d minutes":        "claude %d dakika içinde cevap vermedi",
	"claude did not answer in the expected form":     "claude beklenen biçimde cevap vermedi",
	"claude could not answer: %s":                    "claude cevap veremedi: %s",
	"the proposal has changed, look at it again":     "öneri değişti, yeniden bak",
	"the proposal could not be read: %w":             "öneri okunamadı: %w",
	"the proposal has no tasks":                      "öneride hiç görev yok",
	"a phase of the proposal has more than %d tasks": "önerinin bir fazında %d görevden fazlası var",
	"the proposal uses the id %q twice":              "öneri %q kimliğini iki kez kullanıyor",
	"kule.yaml could not be written: %w":             "kule.yaml yazılamadı: %w",
	"the new plan waits for your approval":           "yeni plan onayını bekliyor",
	"the new plan could not be prepared":             "yeni plan hazırlanamadı",
	"the tasks could not be added to kule.yaml, its phases are written in an unusual way. add them by hand": "görevler kule.yaml dosyasına eklenemedi, fazlar alışılmadık biçimde yazılmış. elle ekle",
	"the plan is finished":                 "plan bitti",
	"the settings could not be opened: %w": "ayarlar açılamadı: %w",
	"codex could not answer: %s":           "codex yanıt veremedi: %s",
	"codex did not answer":                 "codex yanıt vermedi",
	"codex was not found. install the chatgpt app or codex and sign in":                                      "codex bulunamadı. chatgpt uygulamasını veya codex'i kurup giriş yap",
	"the codex conversations could not be read: %w":                                                          "codex sohbetleri okunamadı: %w",
	"from now on you manage the sessions of this project. look at the list and say what should happen next.": "bundan sonra bu projenin oturumlarını sen yönetiyorsun. listeye bak ve sırada ne olması gerektiğini söyle.",
	"no manager is connected":                              "bağlı bir yönetici yok",
	"the manager could not be asked":                       "yöneticiye sorulamadı",
	"the manager did not answer within %d minutes":         "yönetici %d dakika içinde yanıt vermedi",
	"the manager did not answer in the expected form":      "yönetici beklenen biçimde yanıt vermedi",
	"a message for a session that does not exist (%s): %s": "var olmayan bir oturum için mesaj (%s): %s",
	"the manager's messages wait for your approval":        "yöneticinin mesajları onayını bekliyor",
	"the manager has a word for you":                       "yöneticinin sana bir notu var",
	"unknown answer: %s":                                   "bilinmeyen yanıt: %s",
	"this message is no longer waiting":                    "bu mesaj artık beklemiyor",
	"the program ended without an answer":                  "program yanıt vermeden kapandı",
	"from now on you manage the sessions of this project. read its documents first (readme, roadmap, claude.md and the like), then look at the list and say what should happen next.": "bundan sonra bu projenin oturumlarını sen yönetiyorsun. önce belgelerini oku (readme, roadmap, claude.md ve benzerleri), sonra listeye bakıp sırada ne olması gerektiğini söyle.",
	"this is not the address of a chat on chatgpt.com":                       "bu bir chatgpt.com sohbetinin adresi değil",
	"ask the manager what comes next":                                        "yöneticiye sırada ne olduğunu sor",
	"no chat on chatgpt.com is connected":                                    "bağlı bir chatgpt.com sohbeti yok",
	"copy the question first and paste it into the chat":                     "önce soruyu kopyalayıp sohbete yapıştır",
	"what you copied is not the manager's answer. copy the whole code block": "kopyaladığın şey yöneticinin cevabı değil. kod bloğunun tamamını kopyala",
	"a message waits until you open its session":                             "bir mesaj oturumunu açmanı bekliyor",
}
