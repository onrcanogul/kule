# 03 · Veri modeli

Üç şekil var: kullanıcının yazdığı plan dosyası, uygulamanın tuttuğu veritabanı ve arayüze giden anlık görüntü.

## 1. Plan dosyası: `kule.yaml`

Proje kökünde durur ve depoya commit edilir.

```yaml
version: 1
name: backend v1

settings:
  max_parallel: 3        # aynı anda çalışan agent sayısı
  base: develop          # görevlerin açılacağı dal; yazılmazsa ana dal (K-28)
  auto_advance: true     # bağımlılığı biten görevi kendiliğinden başlat
  auto_verify: true      # agent "bitirdim" deyince kontrolü kendiliğinden çalıştır

defaults:
  agent: claude          # claude | codex
  verify: go test ./...

phases:
  - id: 1
    name: kimlik doğrulama
    tasks:
      - id: 1a
        title: User şeması ve migration
        prompt: |
          internal/user altında User modelini ve migration'ı yaz.
          Testleri ekle.
        verify: go test ./internal/user/...
      - id: 1b
        title: JWT login endpoint
        prompt: |
          ...
        verify: go test ./internal/auth/...
      - id: 1c
        title: Refresh token akışı
        prompt: |
          ...

  - id: 2
    name: sipariş
    tasks:
      - id: 2a
        title: Order aggregate
        agent: codex
        prompt: |
          ...
      - id: 2b
        title: Stok rezervasyonu
        needs: [2a, 1a]    # varsayılanı ezer: başka fazdaki göreve de bağlanabilir
        prompt: |
          ...
```

### Kurallar

- `id` plan içinde tekildir. Biçim serbest ama önerilen `<faz><harf>`: `1a`, `2b`.
- Kimlikler her zaman metin olarak okunur: `id: 1` ile `id: "1"` aynıdır. YAML'ın sayı sandığı değerler (`1`, `0b`, `1e3`) için okuyucu ham değeri kullanır.
- **Varsayılan bağımlılık:** bir faz içindeki her görev kendinden önceki göreve bağlıdır. Fazın ilk görevinin bağımlılığı yoktur.
- `base` yalnızca başka göreve bağlı olmayan görevler içindir; bağlı görev, bağlandığı görevin dalından açılır. Dal yoksa görev açılmaz, sessizce ana dala düşmez.
- `needs` yazılırsa varsayılanın yerine geçer. Boş liste (`needs: []`) "hiçbir şeye bağlı değil" demektir.
- Fazlar birbirine bağlı değildir; paralel ilerler. Fazlar arası sıra gerekiyorsa görev düzeyinde `needs` ile kurulur.
- `agent`, `verify` verilmezse `defaults` kullanılır. `verify` hiç yoksa görev kontrolsüz biter ve her zaman inceleme ister.
- `prompt` zorunludur.

### Doğrulama hataları

`kulectl plan validate` şu hataları dosya ve satır numarasıyla verir:

| Hata | Örnek mesaj |
|---|---|
| yinelenen kimlik | `kule.yaml:31: görev kimliği "2a" daha önce 24. satırda kullanılmış` |
| bilinmeyen referans | `kule.yaml:35: "needs" içinde tanımsız görev: "9z"` |
| döngü | `döngü: 2b → 1a → 2b` |
| bilinmeyen agent | `kule.yaml:28: agent "gemini" tanınmıyor (claude, codex)` |
| eksik alan | `kule.yaml:40: görevde "prompt" yok` |

## 2. Veritabanı: SQLite

Kaynak: `internal/store/migrations/001_init.sql` (aşağısı birebir kopyası).

```sql
CREATE TABLE projects (
  id          INTEGER PRIMARY KEY,
  name        TEXT NOT NULL,
  path        TEXT NOT NULL UNIQUE,
  removed     INTEGER NOT NULL DEFAULT 0,
  opened_at   TEXT,
  created_at  TEXT NOT NULL,
  approval    TEXT NOT NULL DEFAULT 'ask'          -- sorulmadan çalışan: ask, safe, all
);

CREATE TABLE plans (
  id             INTEGER PRIMARY KEY,
  project_id     INTEGER NOT NULL UNIQUE REFERENCES projects(id),
  name           TEXT NOT NULL,
  file_hash      TEXT NOT NULL,
  file_settings  TEXT NOT NULL,
  max_parallel   INTEGER NOT NULL DEFAULT 3,
  auto_advance   INTEGER NOT NULL DEFAULT 1,
  auto_verify    INTEGER NOT NULL DEFAULT 1,
  base           TEXT NOT NULL DEFAULT '', -- görevlerin açılacağı dal; boşsa ana dal (K-28)
  run_state      TEXT NOT NULL DEFAULT 'idle',
  changed        INTEGER NOT NULL DEFAULT 0, -- biten görevler bu plana mı ait? (K-22)
  trusted_hash   TEXT NOT NULL DEFAULT '',
  started_at     TEXT,
  created_at     TEXT NOT NULL
);

CREATE TABLE tasks (
  id             INTEGER PRIMARY KEY,
  plan_id        INTEGER NOT NULL REFERENCES plans(id),
  key            TEXT NOT NULL,
  phase_key      TEXT NOT NULL,
  phase_name     TEXT NOT NULL,
  phase_position INTEGER NOT NULL,
  position       INTEGER NOT NULL,
  title          TEXT NOT NULL,
  prompt         TEXT NOT NULL,
  agent          TEXT NOT NULL,
  agent_override TEXT NOT NULL DEFAULT '',
  verify_cmd     TEXT NOT NULL DEFAULT '',
  status         TEXT NOT NULL DEFAULT 'blocked',
  status_reason  TEXT NOT NULL DEFAULT '',
  done_in_turn   INTEGER NOT NULL DEFAULT 0,
  removed        INTEGER NOT NULL DEFAULT 0,
  branch         TEXT NOT NULL DEFAULT '',
  base           TEXT NOT NULL DEFAULT '',
  worktree       TEXT NOT NULL DEFAULT '',
  tmux_name      TEXT NOT NULL DEFAULT '',
  last_message   TEXT NOT NULL DEFAULT '',
  since          TEXT,
  last_event_at  TEXT,
  started_at     TEXT,
  finished_at    TEXT,
  UNIQUE (plan_id, key)
);

CREATE TABLE task_deps (
  task_id   INTEGER NOT NULL REFERENCES tasks(id),
  needs_id  INTEGER NOT NULL REFERENCES tasks(id),
  position  INTEGER NOT NULL,
  PRIMARY KEY (task_id, needs_id)
);

CREATE TABLE sessions (
  id            INTEGER PRIMARY KEY,
  task_id       INTEGER REFERENCES tasks(id),
  agent         TEXT NOT NULL,
  agent_session TEXT NOT NULL,
  cwd           TEXT NOT NULL DEFAULT '',
  tmux_name     TEXT NOT NULL DEFAULT '',
  started_at    TEXT NOT NULL,
  ended_at      TEXT,
  title         TEXT NOT NULL DEFAULT '',          -- görevsiz oturumlar için (K-29)
  status        TEXT NOT NULL DEFAULT 'waiting', -- running, waiting, idle
  reason        TEXT NOT NULL DEFAULT 'turn_ended',
  seen_at       TEXT,
  listed        INTEGER NOT NULL DEFAULT 0,        -- agent'ın kendi listesinde: 1 var, 0 bilinmiyor, -1 arşivli
  shelf         INTEGER NOT NULL DEFAULT 0,        -- 1 süren, -1 eski, 0 kendiliğinden
  note          TEXT NOT NULL DEFAULT '',          -- kullanıcının notu
  outcome       TEXT NOT NULL DEFAULT '',          -- son tur nasıl bitti: asks, waits, done; çalışırken boş
  outcome_text  TEXT NOT NULL DEFAULT '',          -- bunun okunduğu cümle
  UNIQUE (agent, agent_session)
);
CREATE INDEX sessions_task ON sessions(task_id, id);

-- Append only: no update or delete is ever issued against this table.
CREATE TABLE events (
  id          INTEGER PRIMARY KEY,
  uid         TEXT UNIQUE,
  received_at TEXT NOT NULL,
  agent       TEXT NOT NULL,
  session_id  INTEGER REFERENCES sessions(id),
  task_id     INTEGER REFERENCES tasks(id),
  kind        TEXT NOT NULL,
  summary     TEXT NOT NULL DEFAULT '',
  raw         TEXT NOT NULL
);
CREATE INDEX events_task ON events(task_id, id);
CREATE INDEX events_agent ON events(agent, received_at);

CREATE TRIGGER events_no_update BEFORE UPDATE ON events
BEGIN SELECT RAISE(ABORT, 'events is append only'); END;
CREATE TRIGGER events_no_delete BEFORE DELETE ON events
BEGIN SELECT RAISE(ABORT, 'events is append only'); END;

CREATE TABLE permission_requests (
  id          INTEGER PRIMARY KEY,
  task_id     INTEGER REFERENCES tasks(id),
  session_id  INTEGER REFERENCES sessions(id),
  tool_name   TEXT NOT NULL,
  detail      TEXT NOT NULL,
  raw         TEXT NOT NULL,
  decision    TEXT,                                -- allow, deny, ask, expired, auto
  created_at  TEXT NOT NULL,
  expires_at  TEXT NOT NULL,
  decided_at  TEXT
);
CREATE INDEX permission_open ON permission_requests(task_id) WHERE decision IS NULL;

CREATE TABLE verify_runs (
  id          INTEGER PRIMARY KEY,
  task_id     INTEGER NOT NULL REFERENCES tasks(id),
  command     TEXT NOT NULL,
  exit_code   INTEGER,
  summary     TEXT NOT NULL DEFAULT '',
  log_path    TEXT NOT NULL DEFAULT '',
  started_at  TEXT NOT NULL,
  finished_at TEXT
);
CREATE INDEX verify_task ON verify_runs(task_id, id);
```

Notlar:

- Olay iki satırdır: önce `kind = 'raw'` ham satır, sonra ondan türeyen normalize satır (`uid = 'raw:<id>'`). Tablo güncellenmediği için yorum ayrı satıra yazılır; `uid` tekilliği aynı olayın iki kez işlenmesini engeller.
- `file_settings`: dosyadaki son `settings` değerleri. Arayüzden değiştirilen ayar, dosyadaki ayar değişene kadar korunur.
- `agent_override`: `agent değiştir` ile seçilen agent; `kule.yaml` dosyasına yazılmaz.
- Zamanlar UTC, RFC 3339 metin.
- `tasks.status` türetilmiş veridir: `events` tablosu baştan oynatılarak yeniden hesaplanabilmelidir. Bunun testi 1c görevinde yazılır.
- Plan dosyası değiştiğinde görevler `key` üzerinden eşlenir: mevcut görevlerin durumu korunur, yeni görevler eklenir, dosyadan silinen görevler veritabanından silinmez, `removed` olarak işaretlenir.
- İstisna: biten bir görevin prompt'u ya da planın adı değişirse `plans.changed` işaretlenir (K-22). Kullanıcı "sürdür" ya da "baştan başlat" diyene kadar yeni görev başlamaz.

## 3. Arayüz sözleşmesi: `PlanSnapshot`

Arka uç ile arayüz arasındaki tek veri şekli. Durum her değiştiğinde tamamı yeniden gönderilir; veri küçük olduğu için fark hesaplanmaz.

```ts
export const TASK_STATUSES = [
  'blocked', 'ready', 'queued', 'running', 'waiting', 'verifying', 'review', 'failed', 'done',
] as const;
export type TaskStatus = (typeof TASK_STATUSES)[number];

export type AgentName = 'claude' | 'codex';

export type ActionId =
  | 'allow' | 'deny' | 'askInTerminal' | 'runVerify' | 'openDiff' | 'retry' | 'openLog'
  | 'openTerminal' | 'restart' | 'stop' | 'startNow' | 'changeAgent' | 'markDone' | 'rerun';

export type RunState = 'idle' | 'running' | 'paused';

export interface PlanSnapshot {
  project: Project;
  projects: Project[];
  problem?: Problem;
  plan: PlanView;
  phases: PhaseView[];
  attention: string[];
  agents: AgentView[];
  unmatchedSessions: UnmatchedSession[];
  approvals: Approvals;
  collector: { online: boolean; port: number; error?: string };
  environment: {
    kulectlInPath: boolean;
    tmux: boolean;
    notifications: 'granted' | 'denied' | 'unknown';
    hooks: Record<AgentName, HookStatus>;
  };
  generatedAt: string;
}

export type HookStatus = 'missing' | 'waiting' | 'ok';

export interface Project {
  name: string;
  path: string;
}

export interface Problem {
  kind: 'no_project' | 'project_missing' | 'plan_missing' | 'plan_invalid';
  errors: { file: string; line: number; message: string }[];
}

export interface PlanView {
  name: string;
  runState: RunState;
  maxParallel: number;
  autoAdvance: boolean;
  activeSessions: number;
  doneCount: number;
  totalCount: number;
  startedAt?: string;
  finishedAt?: string;
  changed?: boolean; // biten görevler bu plana mı ait? cevap gelene kadar görev başlamaz
  pendingCommands?: string[];
}

export interface PhaseView {
  key: string;
  name: string;
  doneCount: number;
  tasks: TaskView[];
}

export interface TaskView {
  key: string;
  title: string;
  status: TaskStatus;
  statusReason?: string;
  since?: string;
  agent: AgentName;
  needs: string[];
  waitingFor?: string;
  mergeHint?: string[];
  branch?: string;
  verifyCmd?: string;
  lastVerify?: { passed: boolean; summary: string; at: string };
  lastEvent?: TaskEvent;
  lastMessage?: string;
  attention?: Attention;
  stale: boolean;
}

export interface TaskEvent {
  at: string;
  kind: string;
  summary: string;
}

export interface Attention {
  kind: 'permission' | 'permission_terminal' | 'turn_ended' | 'session_closed' | 'no_signal' | 'review' | 'failed';
  detail?: string; // izin için: isteğin tamamı, satır sonlarıyla
  tool?: string;
  permissionId?: number; // cevapla birlikte geri gönderilir
  primary: ActionId;
  secondary: ActionId;
  since: string;
  expiresAt?: string;
}

export interface AgentView {
  name: AgentName;
  openSessions: number;
  taskKeys: string[];
}

export interface UnmatchedSession {
  id: number;
  agent: AgentName;
  title?: string;
  cwd: string;
  status: 'running' | 'waiting' | 'idle';
  statusReason?: string;
  stale: boolean;
  startedAt: string;
  lastEventAt: string;
  current: boolean;
  note?: string;
  stepsDone: number;
  stepsTotal: number;
  step?: string;
  lastMessage?: string;
  request?: SessionRequest; // the oldest open one
  outcome?: Outcome; // how its last turn ended; missing while it works
}

export interface Outcome {
  kind: 'asks' | 'waits' | 'done'; // the user has to answer, something else has to happen first, finished
  text: string; // the agent's words it was read from
}

export interface SessionRequest {
  id: number; // goes back with the answer
  tool: string;
  detail: string; // the whole request, line breaks included
  expiresAt: string;
}

export type ApprovalMode = 'ask' | 'safe' | 'all';

// Approvals is what runs without asking, and how the last requests ended.
export interface Approvals {
  mode: ApprovalMode;
  recent: Answered[];
}

export interface Answered {
  id: number;
  taskKey?: string;
  session?: string; // title, for a session outside the plan
  agent: AgentName;
  detail: string;
  decision: 'allow' | 'deny' | 'ask' | 'expired' | 'auto';
  at: string;
}

// SessionDetail is read on demand for the session the user looks at.
export interface SessionDetail {
  branch?: string;
  prompt?: string;
  promptAt?: string;
  reply?: string;
  replyAt?: string;
  recap?: string; // its own summary of the last turn
  ask?: string; // the question it marked as open for the user
  activity?: string;
  steps: SessionStep[];
}

export interface SessionStep {
  text: string;
  status: 'done' | 'active' | 'pending';
}
```

Go tarafında aynı alanlar `internal/snapshot` içinde `json` etiketleriyle tanımlanır. `testdata/snapshot.json`, `design/ana-pencere.png` içindeki örnek verinin (shop-api, 9 görev, 4 faz) bu tipteki karşılığıdır ve hem Go hem arayüz testlerinde kullanılır.

Arayüze açılan metotlar (Wails servisleri):

```ts
getSnapshot(): Promise<PlanSnapshot>
act(taskKey: string, action: ActionId): Promise<void>
setMaxParallel(n: number): Promise<void>
setAutoAdvance(on: boolean): Promise<void>
answerSession(permission: number, allow: boolean): Promise<void>   // plan dışı oturumun isteği
setApproval(mode: ApprovalMode): Promise<void>
showSession(id: number): Promise<void>                           // ana pencerede
setRunState(state: 'running' | 'paused'): Promise<void>
getTaskEvents(taskKey: string, limit: number): Promise<TaskEvent[]>
getTaskText(taskKey: string, kind: 'diff' | 'log'): Promise<string>   // salt okunur görüntüleyici
```

Notlar:

- `attention` cümle değil **tür + ayrıntı** taşır; cümleyi arayüz `i18n/tr.ts` içinden kurar. `lastEvent` de `kind` + kısa ayrıntı taşır.
- `since`: görevin şu anki duruma girdiği an.
- `problem` doluysa arayüz hata ekranı gösterir; hatalı kaydedilen plan çalışan görevleri silmez, `phases` son geçerli halinde kalır.

Olay: `snapshot:changed` (yük: `PlanSnapshot`).
