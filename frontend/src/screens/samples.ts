import sample from '../../../testdata/snapshot.json';
import type { PlanSnapshot, TaskView, UnmatchedSession } from '../types/snapshot';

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
  { file: 'kule.yaml', line: 31, message: 'task id "2a" is already used on line 24' },
  { file: 'kule.yaml', line: 0, message: 'cycle: 2b → 1a → 2b' },
];

const session: UnmatchedSession = { id: 0, agent: 'claude', cwd: '/Users/demo/shop-api', status: 'idle', stale: false, startedAt: '2026-12-27T09:00:00Z', lastEventAt: '2026-12-27T11:00:00Z', current: true, stepsDone: 0, stepsTotal: 0 };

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
    collector: { online: false, port: 4317, error: 'port 4317 is in use' },
    environment: { ...base.environment, tmux: false, kulectlInPath: false, hooks: { claude: 'waiting', codex: 'missing' } },
    unmatchedSessions: [
      { id: 7, agent: 'codex', cwd: '/Users/demo/notes', status: 'idle', stale: false, startedAt: '2026-12-27T10:00:00Z', lastEventAt: '2026-12-27T11:00:00Z', current: true, stepsDone: 1, stepsTotal: 3, step: 'write the tests', note: 'starts after the payment work' },
      { id: 8, agent: 'claude', title: 'fix the payment flow and write its tests', cwd: '/Users/demo/shop-api', status: 'running', stale: false, startedAt: '2026-12-27T10:00:00Z', lastEventAt: '2026-12-27T11:30:00Z', current: true, stepsDone: 1, stepsTotal: 3, step: 'write the tests', note: 'starts after the payment work' },
      { id: 9, agent: 'claude', title: 'log cleanup', cwd: '/Users/demo/shop-api', status: 'waiting', statusReason: 'permission_terminal', stale: false, startedAt: '2026-12-27T10:00:00Z', lastEventAt: '2026-12-27T11:30:00Z', current: true, stepsDone: 1, stepsTotal: 3, step: 'write the tests', note: 'starts after the payment work' },
    ],
  },
  sessions: {
    ...noPlan,
    problem: { kind: 'plan_missing', errors: [] },
    approvals: { mode: 'safe', recent: [] },
    unmatchedSessions: [
      { ...session, id: 1, title: 'rate limiting for the login', status: 'waiting', statusReason: 'permission', lastEventAt: '2026-12-27T11:01:00Z',
        request: { id: 1, detail: 'docker compose up -d postgres', tool: 'Bash', expiresAt: '2026-12-27T11:04:48Z' } },
      { ...session, id: 2, title: 'invoice pdf layout', lastEventAt: '2026-12-27T10:46:00Z', outcome: { kind: 'asks', text: 'The totals can go below the table or next to it. Which one do you want?' } },
      { ...session, id: 3, title: 'fix the payment flow and write its tests', status: 'running', lastEventAt: '2026-12-27T11:03:00Z', stepsDone: 2, stepsTotal: 5, step: 'write the webhook tests' },
      { ...session, id: 4, title: 'stock report', agent: 'codex', status: 'running', lastEventAt: '2026-12-27T11:02:00Z', stepsDone: 1, stepsTotal: 3, step: 'add the monthly totals' },
      { ...session, id: 5, title: 'load test of the order api', lastEventAt: '2026-12-27T10:31:00Z', outcome: { kind: 'waits', text: 'The run takes about an hour, i am waiting for it to end.' }, note: 'compare with last week' },
      { ...session, id: 6, title: 'refresh token flow', lastEventAt: '2026-12-27T10:12:00Z', stepsDone: 4, stepsTotal: 4, outcome: { kind: 'done', text: 'The refresh endpoint is ready and all 48 tests pass.' } },
      { ...session, id: 7, title: 'log cleanup', lastEventAt: '2026-12-26T15:00:00Z', current: false, outcome: { kind: 'done', text: 'Old logs are removed after 14 days.' } },
    ],
  },
  manager: {
    ...noPlan,
    problem: { kind: 'plan_missing', errors: [] },
    unmatchedSessions: [
      { ...session, id: 1, title: 'invoice pdf layout', outcome: { kind: 'done', text: 'The layout is finished.' } },
      { ...session, id: 2, title: 'stock report', status: 'running', step: 'add the monthly totals' },
      { ...session, id: 3, title: 'log cleanup', outcome: { kind: 'done', text: 'Old logs are removed after 14 days.' } },
      { ...session, id: 4, title: 'load test', agent: 'codex', outcome: { kind: 'done', text: 'The run is over.' } },
    ],
    decisions: [
      { id: 1, text: 'The invoices come before the stock report.', why: 'The accountant needs them in January.', by: 'manager', status: 'changed', replacedBy: 3, at: '2026-12-26T09:00:00Z' },
      { id: 2, text: 'No new payment provider this year.', by: 'user', status: 'holds', at: '2026-12-26T10:00:00Z' },
      { id: 3, text: 'The invoices and the stock report go on at the same time.', why: 'They touch different tables.', by: 'manager', status: 'holds', at: '2026-12-27T10:12:20Z' },
      { id: 4, text: 'The audit log is kept for a year.', by: 'user', status: 'takenBack', at: '2026-12-27T10:20:00Z' },
    ],
    workSheet: { name: 'shop-api_work_sheet.xlsx', own: true, open: 9, total: 31, at: '2026-12-27T10:52:00Z', found: [] },
    manager: {
      name: 'shop roadmap', web: false, unasked: 0, copied: false, auto: false, listening: false, askedAt: '2026-12-27T11:03:00Z',
      relays: [
        { id: 1, kind: 'report', session: 3, sessionName: 'log cleanup', text: 'Old logs are removed after 14 days.', status: 'done', auto: false, at: '2026-12-27T10:12:00Z' },
        { id: 2, kind: 'note', text: 'The login work is complete. The invoices are next.', status: 'done', auto: false, at: '2026-12-27T10:12:20Z' },
        { id: 3, kind: 'message', session: 1, sessionName: 'invoice pdf layout', text: 'Start on the layout. Leave the stock tables alone, another session is changing them.', status: 'done', auto: false, at: '2026-12-27T10:12:20Z' },
        { id: 4, kind: 'message', session: 1, sessionName: 'invoice pdf layout', text: 'Add the totals below the table, then write the tests for it.', status: 'proposed', auto: false, at: '2026-12-27T11:02:00Z' },
        { id: 5, kind: 'message', session: 2, sessionName: 'stock report', text: 'Use the new date column.', status: 'queued', auto: true, at: '2026-12-27T11:02:00Z' },
        { id: 6, kind: 'message', session: 3, sessionName: 'log cleanup', text: 'Do the same for the audit log.', status: 'queued', auto: false, at: '2026-12-27T11:02:00Z' },
        { id: 7, kind: 'message', session: 4, sessionName: 'load test', text: 'Run it again with 200 users.', status: 'queued', auto: false, at: '2026-12-27T11:02:00Z' },
      ],
    },
  },
  chat: {
    ...noPlan,
    problem: { kind: 'plan_missing', errors: [] },
    unmatchedSessions: [{ ...session, id: 1, title: 'invoice pdf layout', outcome: { kind: 'done', text: 'The layout is finished.' } }],
    manager: {
      web: true, unasked: 1, copied: false, auto: false, listening: true,
      relays: [{ id: 1, kind: 'report', session: 1, sessionName: 'invoice pdf layout', text: 'The layout is finished.', status: 'queued', auto: false, at: '2026-12-27T11:02:00Z' }],
    },
  },
  draft: {
    ...base,
    draft: {
      id: 1, status: 'ready', startedAt: '2026-12-27T11:01:00Z',
      request: 'add a password reset. the mail for it can be written at the same time.',
      phases: [
        { key: '5', name: 'password reset', tasks: [
          { key: '5a', title: 'Reset token and endpoint', prompt: 'Add POST /password/reset to internal/auth.\nThe token is valid for 30 minutes and works once.', verifyCmd: 'go test ./internal/auth/...', needs: [] },
          { key: '5b', title: 'Reset page', prompt: 'Add the page that takes the token and the new password.', needs: [] },
        ] },
        { key: '6', name: 'mail', tasks: [
          { key: '6a', title: 'Reset mail', prompt: 'Write the mail template in English and Turkish.', verifyCmd: 'go test ./internal/mail/...', needs: [] },
          { key: '6b', title: 'Send it', prompt: 'Send the mail from the endpoint.', verifyCmd: 'go test ./...', needs: ['6a', '5a'] },
        ] },
      ],
    },
  },
};
