// Every UI string lives here, grouped by section. {name} marks a parameter.
// A second language only needs another file with the same keys.
export const tr = {
  'app.name': 'kule',

  // status
  'status.done': 'bitti',
  'status.running': 'çalışıyor',
  'status.verifying': 'kontrol ediliyor',
  'status.permission': 'izin bekliyor',
  'status.waiting': 'cevap bekliyor',
  'status.review': 'kontrol sende',
  'status.failed': 'kontrol kaldı',
  'status.ready': 'hazır',
  'status.launching': 'başlatılıyor',
  'status.queued': 'yuva bekliyor',
  'status.blocked': 'sırada',
  'status.stale': '{status} · {duration} sessiz',

  // agents
  'agent.claude': 'claude code',
  'agent.codex': 'codex',

  // time
  'time.now': 'şimdi',
  'time.minutes': '{m} dk',
  'time.hours': '{h} sa',
  'time.hoursMinutes': '{h} sa {m} dk',
  'time.days': '{d} gün',
  'time.yesterday': 'dün {clock}',

  // primitives
  'stepper.before': 'aynı anda',
  'stepper.after': 'agent',
  'stepper.less': 'paralel agent sayısını azalt',
  'stepper.more': 'paralel agent sayısını artır',

  // top bar
  'top.search': '/  görev, agent veya dal ara',
  'top.searchLabel': 'ara',
  'top.online': 'bağlantı açık',
  'top.offline': 'bağlantı yok',
  'top.projects': 'proje değiştir, açık olan: {name}',
  'top.noProject': 'proje yok',
  'projects.add': 'proje ekle',
  'projects.remove': '{name} projesini kaldır',
  'projects.removeNote': 'yalnızca listeden çıkar, dosyalara dokunulmaz.',

  // plan pane
  'plan.title': 'plan',
  'plan.progress': '{done}/{total} görev bitti',
  'plan.running': 'çalışıyor',
  'plan.paused': 'duraklatıldı',
  'plan.idle': 'başlamadı',
  'plan.finished': 'tamamlandı',
  'plan.auto': 'sıradakini otomatik başlat',
  'plan.pause': 'duraklat',
  'plan.resume': 'devam et',
  'plan.start': 'planı başlat',
  'plan.edit': 'planı düzenle',
  'plan.pausedNote': "duraklatıldı: çalışan agent'lar devam eder, yeni görev başlamaz.",

  // attention pane
  'attention.title': 'sıra sende',
  'attention.empty': 'şu an senden beklenen bir şey yok.',
  'attention.planDone': 'plan tamamlandı. {n} görev, {duration}.',
  'attention.permission': '{agent} izin istiyor: {detail}',
  'attention.permission_terminal': 'terminalde izin bekliyor: {detail}',
  'attention.turn_ended': '{agent} durdu, cevabını bekliyor',
  'attention.session_closed': '{agent} oturumu kapandı',
  'attention.review': '{agent} işi bitirdi, kontrol etmeni bekliyor',
  'attention.failed': '{agent} bitirdi ama {detail}',
  'attention.failedPlain': 'kontrol kaldı',
  'attention.toolPlain': 'bir araç',
  'attention.expires': '{n} sn sonra terminale düşer',

  // board
  'board.title': 'görev planı',
  'board.active': "şu an {ratio} agent çalışıyor",
  'board.step': '{n}. adım',
  'board.note': "satırlar aynı anda ilerler. satırın içinde görevler soldan sağa, önceki bitince başlar. görevi hangi agent'ın yaptığı kartın altında yazar.",
  'card.waitingFor': '{key} bitince başlar',
  'card.meta': '{agent} · {when}',
  'card.stopped': 'durduruldu',
  'card.launchFailed': 'başlatılamadı',

  // agents pane
  'agents.title': "agent'lar",
  'agents.open': '{n} açık oturum',
  'agents.unmatched': 'görevsiz oturum · {cwd}',
  'agents.bind': 'göreve bağla',
  'agents.bindTo': '{key} görevine bağla',

  // task detail
  'detail.label': 'seçili görev',
  'detail.phase': 'faz {key} · {name}',
  'detail.agent': 'agent',
  'detail.branch': 'dal',
  'detail.noBranch': 'başlayınca açılır',
  'detail.lastEvent': 'son olay',
  'detail.noEvent': 'henüz başlamadı',
  'detail.verify': 'bitince çalışacak kontrol',
  'detail.noVerify': 'kontrol komutu yok, incelemeyi sen yaparsın',
  'detail.verifyNever': 'henüz çalıştırılmadı',
  'detail.verifyPassed': 'geçti · {at}',
  'detail.verifyFailed': 'kaldı · {summary} · {at}',
  'detail.message': "agent'ın son mesajı",
  'detail.mergeHint': 'dal {base} üzerinden açıldı. diğer bağımlılıkları kendin birleştir: {others}',
  'detail.confirmStart': '{key} henüz bitmedi. yine de başlatılsın mı?',
  'detail.confirmYes': 'başlat',
  'detail.confirmNo': 'vazgeç',

  // actions
  'action.allow': 'izin ver',
  'action.deny': 'reddet',
  'action.askInTerminal': 'terminalde sor',
  'action.runVerify': 'kontrolü çalıştır',
  'action.openDiff': "diff'i aç",
  'action.retry': 'tekrar dene',
  'action.openLog': 'logu aç',
  'action.openTerminal': 'terminale git',
  'action.restart': 'yeniden başlat',
  'action.stop': 'durdur',
  'action.startNow': 'şimdi başlat',
  'action.changeAgent': 'agent değiştir',
  'action.markDone': 'bitti say',
  'action.rerun': 'yeniden çalıştır',
  'busy.allow': 'izin veriliyor…',
  'busy.deny': 'reddediliyor…',
  'busy.askInTerminal': 'bırakılıyor…',
  'busy.runVerify': 'başlatılıyor…',
  'busy.openDiff': 'açılıyor…',
  'busy.retry': 'gönderiliyor…',
  'busy.openLog': 'açılıyor…',
  'busy.openTerminal': 'açılıyor…',
  'busy.restart': 'başlatılıyor…',
  'busy.stop': 'durduruluyor…',
  'busy.startNow': 'başlatılıyor…',
  'busy.changeAgent': 'değiştiriliyor…',
  'busy.markDone': 'işaretleniyor…',
  'busy.rerun': 'başlatılıyor…',

  'notice.agentChanged': '{key} artık {agent} ile başlayacak. kule.yaml değişmedi, seçimi yalnızca kule hatırlar.',

  // events
  'event.session_started': 'oturum açıldı',
  'event.prompt_submitted': 'mesaj gönderildi',
  'event.tool_used': 'araç çalıştı: {summary}',
  'event.toolEdit': 'dosya düzenleniyor',
  'event.toolShell': 'komut çalıştırılıyor',
  'event.permission_requested': 'izin istendi',
  'event.permission_resolved': 'izin cevaplandı',
  'event.permission_expired': 'izin terminale bırakıldı',
  'event.turn_completed': 'tur bitti',
  'event.done_reported': 'bitti bildirildi',
  'event.session_ended': 'oturum kapandı',
  'event.verify_started': 'kontrol başladı',
  'event.verify_passed': 'kontrol geçti',
  'event.verify_failed': 'kontrol kaldı',
  'event.launch_failed': 'başlatılamadı: {summary}',
  'event.user_action': 'eylem: {summary}',

  // status bar
  'bar.total': 'görev',
  'bar.done': 'bitti',
  'bar.attention': 'sıra sende',
  'bar.running': 'çalışıyor',
  'bar.waiting': 'sırada',
  'bar.move': 'gezin',
  'bar.open': 'aç',
  'bar.pause': 'duraklat',
  'bar.help': 'yardım',

  // menu bar window
  'menu.plan': 'plan {status}',
  'menu.permission': 'izin istiyor',
  'menu.running': 'çalışıyor',
  'menu.next': 'sırada',
  'menu.open': 'pencereyi aç',
  'menu.pause': 'planı duraklat',
  'menu.resume': 'devam et',
  'menu.start': 'planı başlat',

  // keyboard
  'key.enter': 'enter',
  'key.space': 'boşluk',
  'key.escape': 'esc',
  'help.title': 'kısayollar',
  'help.move': 'sonraki / önceki görev',
  'help.row': 'aynı satırda önceki / sonraki adım',
  'help.primary': 'seçili görevin birincil eylemi',
  'help.secondary': 'seçili görevin ikincil eylemi',
  'help.pause': 'planı duraklat / devam ettir',
  'help.search': 'aramaya odaklan',
  'help.attention': 'sıra sendeki ilk göreve git',
  'help.list': 'bu listeyi aç / kapat',
  'help.escape': 'aramadan ya da pencereden çık',
  'help.close': 'kapat',
  'help.notifications.granted': 'bildirimler açık.',
  'help.notifications.denied': 'bildirimler kapalı. sistem ayarları > bildirimler > kule içinden açabilirsin.',
  'help.notifications.unknown': 'bildirim izni ilk bildirimde sorulur.',

  // problems and strips
  'problem.no_project.title': 'proje yok',
  'problem.no_project.text': 'kule bir git deposundaki kule.yaml planını yürütür. başlamak için projenin klasörünü seç.',
  'problem.project_missing.title': 'proje bulunamadı',
  'problem.project_missing.text': '{path} artık yerinde değil. klasörü geri taşı ya da projeyi listeden kaldır.',
  'problem.plan_missing.title': 'plan yok',
  'problem.plan_missing.text': '{path} içinde kule.yaml yok. açıklamalı, iki fazlı bir örnek oluşturabilirim.',
  'problem.plan_invalid.title': 'plan hatalı',
  'problem.plan_invalid.text': 'kule.yaml düzelene kadar son geçerli plan yürür.',
  'problem.addProject': 'bir proje ekle',
  'problem.removeProject': 'listeden kaldır',
  'problem.createPlan': 'örnek plan oluştur',
  'problem.setup': 'bağlantıları kur',
  'problem.openFile': 'dosyayı aç',

  // trust
  'trust.title': 'komutları onayla',
  'trust.text': 'bu plan aşağıdaki kontrol komutlarını bilgisayarında çalıştıracak. sen onaylamadan hiçbir görev başlamaz. komutlar değişirse yeniden sorulur.',
  'trust.approve': 'okudum, onayla',

  // strips under the top bar
  'strip.missing': '{agent} bağlı değil',
  'strip.waiting': '{agent} bağlantısı bekleniyor: henüz hiç olay gelmedi',
  'strip.tmux': 'tmux kurulu değil: görevler kule içinden başlatılamaz',
  'strip.nextPort': 'başka port dene',
  'strip.details': 'ne yapmalı',

  // setup
  'setup.title': 'bağlantılar',
  'setup.listener': 'olay dinleyici',
  'setup.listening': 'açık · port {port}',
  'setup.closed': 'kapalı · port {port}',
  'setup.hook.ok': 'bağlı',
  'setup.hook.waiting': 'bekleniyor',
  'setup.hook.missing': 'bağlı değil',
  'setup.why.claude': "bağla, projenin .claude/settings.local.json dosyasına kule'nin hook'larını ekler. kule'nin açtığı görevler bu adım olmadan da çalışır; kendi terminalinde açtığın oturumlar ancak bağlıyken görünür.",
  'setup.why.codex': "bağla, codex'in kullanıcı ayarındaki hooks.json dosyasına kule'nin hook'larını ekler. codex görevleri bu adım olmadan başlamaz.",
  'setup.next.claude': 'hook yazıldı. ilk oturumdan olay gelince bağlı görünür.',
  'setup.next.codex': "hook yazıldı ama codex onu sen güvenmeden çalıştırmaz: codex'i aç, /hooks yaz ve kule hook'larına güven. ilk olay gelince bağlı görünür.",
  'setup.connect': 'bağla',
  'setup.disconnect': 'bağlantıyı kaldır',
  'setup.changed': 'değişen dosya: {path}',
  'setup.unchanged': 'dosya zaten öyleydi: {path}',
  'setup.backup': 'yedek: {path}',
  'setup.found': 'kurulu',
  'setup.notFound': 'kurulu değil',
  'setup.optional': "terminal PATH'inde değil",
  'setup.tmuxWhy': 'kule görevleri tmux içinde açar. olmadan da kendi açtığın oturumları izleyebilirsin.',
  'setup.kulectlWhy': "gerekli değil: hook'lar ve kule'nin açtığı görevler kendi yolunu kullanır. yalnızca terminalde elle kulectl yazmak istersen lazım olur.",
  'setup.link': 'kulectl bağlantısı oluştur',
  'setup.linked': 'bağlantı oluşturuldu: {path}',
  'setup.linkedOffPath': "bağlantı oluşturuldu: {path}. bu klasör PATH'inde değil; kabuk ayarına (ör. ~/.zshrc) eklemen gerekiyor.",

  // viewer
  'viewer.diff': '{key} · diff',
  'viewer.log': '{key} · kontrol logu',
  'viewer.empty': 'gösterilecek bir şey yok.',
  'viewer.close': 'kapat',

  // gallery
  'gallery.markers': 'işaretler',
  'gallery.controls': 'kontroller',
  'gallery.screens': 'ekranlar',
} as const;

export type TextKey = keyof typeof tr;
export type Params = Record<string, string | number>;

export function t(key: TextKey, params?: Params): string {
  const text: string = tr[key];
  return params ? text.replace(/\{(\w+)\}/g, (all, name: string) => String(params[name] ?? all)) : text;
}
