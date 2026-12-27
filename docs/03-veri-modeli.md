# 03 · Veri modeli

Üç şekil var: kullanıcının yazdığı plan dosyası, uygulamanın tuttuğu veritabanı ve arayüze giden anlık görüntü.

## 1. Plan dosyası: `kule.yaml`

Proje kökünde durur ve depoya commit edilir.

```yaml
version: 1
name: backend v1

settings:
  max_parallel: 3        # aynı anda çalışan agent sayısı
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

```sql
CREATE TABLE projects (
  id          INTEGER PRIMARY KEY,
  name        TEXT NOT NULL,
  path        TEXT NOT NULL UNIQUE,        -- deponun mutlak yolu
  created_at  TEXT NOT NULL
);

CREATE TABLE plans (
  id            INTEGER PRIMARY KEY,
  project_id    INTEGER NOT NULL REFERENCES projects(id),
  name          TEXT NOT NULL,
  file_hash     TEXT NOT NULL,              -- kule.yaml içerik özeti; değişince yeniden yüklenir
  max_parallel  INTEGER NOT NULL DEFAULT 3,
  auto_advance  INTEGER NOT NULL DEFAULT 1,
  auto_verify   INTEGER NOT NULL DEFAULT 1,
  run_state     TEXT NOT NULL DEFAULT 'idle',  -- idle | running | paused
  created_at    TEXT NOT NULL
);

CREATE TABLE tasks (
  id            INTEGER PRIMARY KEY,
  plan_id       INTEGER NOT NULL REFERENCES plans(id),
  key           TEXT NOT NULL,              -- "1b"
  phase_key     TEXT NOT NULL,              -- "1"
  phase_name    TEXT NOT NULL,
  position      INTEGER NOT NULL,           -- faz içindeki sıra, 0'dan
  title         TEXT NOT NULL,
  prompt        TEXT NOT NULL,
  agent         TEXT NOT NULL,              -- claude | codex
  verify_cmd    TEXT,
  status        TEXT NOT NULL DEFAULT 'blocked',
  status_reason TEXT,                       -- "permission" | "turn_ended" | "verify_failed" | ...
  branch        TEXT,
  worktree      TEXT,
  last_message  TEXT,
  last_event_at TEXT,
  started_at    TEXT,
  finished_at   TEXT,
  UNIQUE (plan_id, key)
);

CREATE TABLE task_deps (
  task_id     INTEGER NOT NULL REFERENCES tasks(id),
  needs_id    INTEGER NOT NULL REFERENCES tasks(id),
  PRIMARY KEY (task_id, needs_id)
);

CREATE TABLE sessions (
  id            INTEGER PRIMARY KEY,
  task_id       INTEGER REFERENCES tasks(id),   -- eşlenemeyen oturumda NULL
  agent         TEXT NOT NULL,
  agent_session TEXT NOT NULL,              -- agent'ın kendi session_id değeri
  cwd           TEXT,
  tmux_name     TEXT,
  started_at    TEXT NOT NULL,
  ended_at      TEXT,
  UNIQUE (agent, agent_session)
);

CREATE TABLE events (                       -- yalnızca eklenir
  id          INTEGER PRIMARY KEY,
  received_at TEXT NOT NULL,
  agent       TEXT NOT NULL,
  session_id  INTEGER REFERENCES sessions(id),
  task_id     INTEGER REFERENCES tasks(id),
  kind        TEXT NOT NULL,                -- normalize edilmiş tür, bkz. docs/04
  summary     TEXT,                         -- arayüzde gösterilen tek satır
  raw         TEXT NOT NULL                 -- ham hook yükü (JSON)
);
CREATE INDEX events_task ON events(task_id, id);

CREATE TABLE permission_requests (
  id          INTEGER PRIMARY KEY,
  task_id     INTEGER REFERENCES tasks(id),
  session_id  INTEGER REFERENCES sessions(id),
  tool_name   TEXT NOT NULL,
  detail      TEXT NOT NULL,                -- gösterilecek komut ya da dosya
  raw         TEXT NOT NULL,
  decision    TEXT,                         -- allow | deny | NULL (bekliyor) | expired
  created_at  TEXT NOT NULL,
  decided_at  TEXT
);

CREATE TABLE verify_runs (
  id          INTEGER PRIMARY KEY,
  task_id     INTEGER NOT NULL REFERENCES tasks(id),
  command     TEXT NOT NULL,
  exit_code   INTEGER,
  log_path    TEXT,
  started_at  TEXT NOT NULL,
  finished_at TEXT
);

CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY);
```

Notlar:

- Zamanlar UTC, RFC 3339 metin.
- `tasks.status` türetilmiş veridir: `events` tablosu baştan oynatılarak yeniden hesaplanabilmelidir. Bunun testi 1c görevinde yazılır.
- Plan dosyası değiştiğinde görevler `key` üzerinden eşlenir: mevcut görevlerin durumu korunur, yeni görevler eklenir, dosyadan silinen görevler veritabanından silinmez, `removed` olarak işaretlenir.

## 3. Arayüz sözleşmesi: `PlanSnapshot`

Arka uç ile arayüz arasındaki tek veri şekli. Durum her değiştiğinde tamamı yeniden gönderilir; veri küçük olduğu için fark hesaplanmaz.

```ts
export type TaskStatus =
  | 'blocked' | 'ready' | 'queued' | 'running'
  | 'waiting' | 'review' | 'verifying' | 'done' | 'failed';

export type AgentName = 'claude' | 'codex';

export interface PlanSnapshot {
  project: { name: string; path: string };
  plan: {
    name: string;
    runState: 'idle' | 'running' | 'paused';
    maxParallel: number;
    autoAdvance: boolean;
    activeSessions: number;        // yuva tutan oturum sayısı
    doneCount: number;
    totalCount: number;
  };
  phases: PhaseView[];
  attention: string[];             // "sıra sende" görev kimlikleri, en eski en üstte
  agents: AgentView[];
  collector: { online: boolean; port: number };
  generatedAt: string;
}

export interface PhaseView {
  key: string;                     // "1"
  name: string;
  doneCount: number;
  tasks: TaskView[];               // position sırasıyla
}

export interface TaskView {
  key: string;                     // "1b"
  title: string;
  status: TaskStatus;
  statusReason?: string;
  agent: AgentName;
  needs: string[];
  waitingFor?: string;             // blocked ise: bitmesi beklenen ilk görev kimliği
  branch?: string;
  verifyCmd?: string;
  lastVerify?: { passed: boolean; summary: string; at: string };
  lastEvent?: { at: string; summary: string };
  lastMessage?: string;
  attention?: {                    // sıra sende ise
    sentence: string;              // "claude code izin istiyor: docker compose up -d postgres"
    primary: ActionId;
    secondary: ActionId;
    since: string;
  };
  stale: boolean;
}

export interface AgentView {
  name: AgentName;
  openSessions: number;
  taskKeys: string[];              // bitmemiş ve başlamış görevler
}

export type ActionId =
  | 'allow' | 'deny' | 'runVerify' | 'openDiff' | 'retry' | 'openLog'
  | 'openTerminal' | 'stop' | 'startNow' | 'changeAgent' | 'markDone' | 'rerun';
```

Go tarafında aynı alanlar `internal/snapshot` içinde `json` etiketleriyle tanımlanır. `testdata/snapshot.json`, `design/ana-pencere.png` içindeki örnek verinin (shop-api, 9 görev, 4 faz) bu tipteki karşılığıdır ve hem Go hem arayüz testlerinde kullanılır.

Arayüze açılan metotlar (Wails servisleri):

```ts
getSnapshot(): Promise<PlanSnapshot>
act(taskKey: string, action: ActionId): Promise<void>
setMaxParallel(n: number): Promise<void>
setAutoAdvance(on: boolean): Promise<void>
setRunState(state: 'running' | 'paused'): Promise<void>
getTaskEvents(taskKey: string, limit: number): Promise<{ at: string; summary: string }[]>
```

Olay: `snapshot:changed` (yük: `PlanSnapshot`).
