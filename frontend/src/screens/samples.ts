import sample from '../../../testdata/snapshot.json';
import type { PlanSnapshot, TaskView } from '../types/snapshot';

// Sample situations for the gallery and tests, all derived from the design data.
export const base = sample as PlanSnapshot;

const mapTasks = (snap: PlanSnapshot, fn: (task: TaskView, index: number) => TaskView): PlanSnapshot => {
  let i = 0;
  const phases = snap.phases.map((p) => {
    const tasks = p.tasks.map((x) => fn(x, i++));
    return { ...p, tasks, doneCount: tasks.filter((x) => x.status === 'done').length };
  });
  return { ...snap, phases };
};
const reset = ({ key, title, agent, needs, verifyCmd }: TaskView): TaskView => ({ key, title, agent, needs, verifyCmd, status: 'blocked', stale: false });
const noPlan: PlanSnapshot = { ...base, phases: [], attention: [], agents: [], plan: { ...base.plan, name: '', runState: 'idle', doneCount: 0, totalCount: 0, activeSessions: 0, startedAt: undefined } };
const planErrors = [
  { file: 'kule.yaml', line: 31, message: 'görev kimliği "2a" daha önce 24. satırda kullanılmış' },
  { file: 'kule.yaml', line: 0, message: 'döngü: 2b → 1a → 2b' },
];

export const samples: Record<string, PlanSnapshot> = {
  main: base,
  'no-project': { ...noPlan, project: { name: '', path: '' }, projects: [], problem: { kind: 'no_project', errors: [] } },
  'project-missing': { ...noPlan, problem: { kind: 'project_missing', errors: [] } },
  'plan-missing': { ...noPlan, problem: { kind: 'plan_missing', errors: [] } },
  'plan-invalid': { ...base, problem: { kind: 'plan_invalid', errors: planErrors } },
  idle: {
    ...mapTasks(base, (x) => ({ ...reset(x), ...(x.needs.length ? { waitingFor: x.needs[0] } : { status: 'ready' as const }) })),
    attention: [],
    agents: base.agents.map((a) => ({ ...a, openSessions: 0, taskKeys: [] })),
    plan: { ...base.plan, runState: 'idle', doneCount: 0, activeSessions: 0, startedAt: undefined },
  },
  changed: { ...base, plan: { ...base.plan, changed: true } },
  untrusted: { ...base, plan: { ...base.plan, pendingCommands: ['go test ./internal/user/...', 'go test ./internal/stock/...'] } },
  finished: {
    ...mapTasks(base, (x) => ({ ...reset(x), status: 'done', since: '2026-12-27T11:00:00Z', branch: `task/${x.key}` })),
    attention: [],
    agents: base.agents.map((a) => ({ ...a, openSessions: 0, taskKeys: [] })),
    plan: { ...base.plan, doneCount: 9, activeSessions: 0, finishedAt: '2026-12-27T11:42:00Z' },
  },
  long: {
    ...base,
    phases: base.phases.map((p, i) => (i ? p : { ...p, tasks: [...p.tasks, ...['1d', '1e', '1f'].map((key, j) => ({ ...p.tasks[2], key, waitingFor: ['1c', '1d', '1e'][j] }))] })),
  },
  offline: {
    ...base,
    collector: { online: false, port: 4317, error: '4317 portu kullanımda' },
    environment: { ...base.environment, tmux: false, kulectlInPath: false, hooks: { claude: 'waiting', codex: 'missing' } },
    unmatchedSessions: [
      { id: 7, agent: 'codex', cwd: '/Users/demo/notes', status: 'idle', stale: false, startedAt: '2026-12-27T10:00:00Z', lastEventAt: '2026-12-27T11:00:00Z', current: true, stepsDone: 1, stepsTotal: 3, step: 'testleri yaz', note: 'ödeme bitince başlayacak' },
      { id: 8, agent: 'claude', title: 'ödeme akışını düzelt ve testlerini yaz', cwd: '/Users/demo/shop-api', status: 'running', stale: false, startedAt: '2026-12-27T10:00:00Z', lastEventAt: '2026-12-27T11:30:00Z', current: true, stepsDone: 1, stepsTotal: 3, step: 'testleri yaz', note: 'ödeme bitince başlayacak' },
      { id: 9, agent: 'claude', title: 'günlük temizliği', cwd: '/Users/demo/shop-api', status: 'waiting', statusReason: 'permission_terminal', stale: false, startedAt: '2026-12-27T10:00:00Z', lastEventAt: '2026-12-27T11:30:00Z', current: true, stepsDone: 1, stepsTotal: 3, step: 'testleri yaz', note: 'ödeme bitince başlayacak' },
    ],
  },
};
