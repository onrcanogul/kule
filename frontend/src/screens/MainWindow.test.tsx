import { act, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, expect, test, vi } from 'vitest';
import type { Backend } from '../backend';
import { t } from '../i18n';
import { createFakeBackend } from '../backend.fake';
import { createStore, viewOf } from '../store';
import type { ActionId, PlanSnapshot, TaskStatus, TaskView, UnmatchedSession } from '../types/snapshot';
import { MainWindow } from './MainWindow';
import { base, samples } from './samples';

async function open(snapshot: PlanSnapshot = base, patch: Partial<Backend> = {}) {
  let push: (s: PlanSnapshot) => void = () => {};
  const fake = createFakeBackend(snapshot, () => {});
  const backend: Backend = {
    ...fake,
    act: vi.fn(async () => {}),
    onSnapshot: (fn) => { push = fn; return fake.onSnapshot(fn); },
    ...patch,
  };
  const store = createStore(backend);
  render(<MainWindow store={store} fixedNow={new Date(snapshot.generatedAt)} />);
  await act(async () => { store.connect(); });
  if (snapshot.unmatchedSessions.length > 0) act(() => store.setView('sessions'));
  return { store, backend, user: userEvent.setup(), push: (s: PlanSnapshot) => act(() => push(s)) };
}

const detail = () => within(screen.getByLabelText('selected task'));
const withTask = (key: string, patch: Partial<TaskView>): PlanSnapshot => ({
  ...base,
  phases: base.phases.map((p) => ({ ...p, tasks: p.tasks.map((x) => (x.key === key ? { ...x, ...patch } : x)) })),
});

beforeEach(() => {
  vi.spyOn(console, 'error').mockImplementation((...a) => { throw new Error(a.join(' ')); });
});
afterEach(() => { vi.restoreAllMocks(); });

test('shows every text of the design', async () => {
  const { store } = await open();
  act(() => store.select('2b'));
  const text = document.body.textContent!;
  for (const want of [
    'shop-api', 'connected', 'backend v1', '2/9 tasks done', 'up to', 'auto-start next task', 'edit plan',
    'claude code finished and waits for your review', 'claude code asks for permission: docker compose up -d postgres', 'codex finished, but 2 tests failed',
    '2/3 agents working now', 'step 3', 'claude code · 13:20', 'codex · 12:57', 'claude code · 6 min', 'codex · 18 min', 'starts after 1b',
    '2 open sessions', 'phase 2 · orders', 'task/2b-stock', '14:01permission requested', '$ go test ./internal/stock/...', 'has not run yet',
    'I need to start the Postgres container for the integration test.', '9 tasks · 2 done · 3 your turn · 1 working · 3 up next',
  ]) expect(text).toContain(want);
  expect(document.querySelectorAll('.stub[data-kind="solid"]')).toHaveLength(2);
  expect(document.querySelectorAll('.stub[data-kind="dashed"]')).toHaveLength(3);
  expect(document.querySelectorAll('.card[data-pending="true"]')).toHaveLength(3);
});

test('card, attention row and agent row select the same task', async () => {
  const { user } = await open();
  for (const selector of ['.card', '.attention-text', '.agent-task']) {
    await user.click(document.querySelector('.card[data-select="1a"]')!);
    await user.click(document.querySelector(`${selector}[data-select="1b"]`)!);
    expect(detail().getByText('JWT login endpoint')).toBeTruthy();
    expect(document.querySelectorAll('[data-select="1b"][aria-pressed="true"]')).toHaveLength(3);
  }
});

const table: [TaskStatus, string | undefined, TaskView['attention'] | undefined, string, string][] = [
  ['waiting', 'permission', { kind: 'permission', primary: 'allow', secondary: 'deny', since: '' }, 'allow', 'deny'],
  ['waiting', 'turn_ended', { kind: 'turn_ended', primary: 'openTerminal', secondary: 'markDone', since: '' }, 'go to terminal', 'mark as done'],
  ['waiting', 'session_closed', { kind: 'session_closed', primary: 'restart', secondary: 'markDone', since: '' }, 'restart', 'mark as done'],
  ['running', undefined, undefined, 'go to terminal', 'stop'],
  ['verifying', undefined, undefined, 'go to terminal', 'stop'],
  ['review', undefined, { kind: 'review', primary: 'runVerify', secondary: 'openDiff', since: '' }, 'run the check', "open diff"],
  ['failed', 'verify_failed', { kind: 'failed', primary: 'retry', secondary: 'openLog', since: '' }, 'try again', 'open log'],
  ['done', undefined, undefined, "open diff", 'run again'],
  ['blocked', undefined, undefined, 'start now', 'change agent'],
  ['ready', undefined, undefined, 'start now', 'change agent'],
  ['queued', undefined, undefined, 'start now', 'change agent'],
];
test.each(table)('%s/%s offers its two actions', async (status, statusReason, attention, primary, secondary) => {
  const { store } = await open(withTask('1c', { status, statusReason, attention }));
  act(() => store.select('1c'));
  const buttons = detail().getAllByRole('button').map((b) => b.textContent);
  expect(buttons.slice(0, 2)).toEqual([`${primary}enter`, `${secondary}t`]);
});

test('every task can be reached and acted on without a mouse', async () => {
  const { user, store, backend } = await open();
  act(() => store.select('1a'));
  const seen = ['1a'];
  for (let i = 0; i < 8; i++) {
    await user.keyboard('j');
    seen.push(store.getState().selected!);
  }
  expect(seen).toEqual(['1a', '1b', '1c', '2a', '2b', '2c', '3a', '3b', '4a']);
  await user.keyboard('j');
  expect(store.getState().selected).toBe('4a');
  await user.keyboard('{Enter}');
  expect(backend.act).toHaveBeenLastCalledWith('4a', 'retry');
  await user.keyboard('kkkk');
  expect(store.getState().selected).toBe('2b');
  await user.keyboard('t');
  expect(backend.act).toHaveBeenLastCalledWith('2b', 'deny', 1);
  await user.keyboard('hh');
  expect(store.getState().selected).toBe('2a');
  await user.keyboard('l');
  expect(store.getState().selected).toBe('2b');
  await user.keyboard('gs');
  expect(store.getState().selected).toBe('4a');
  await user.keyboard(' ');
  expect(store.getState().snapshot!.plan.runState).toBe('paused');
  expect(screen.getByText(/no new task starts/)).toBeTruthy();
});

test('enter on a selected card runs its action, on another card selects it', async () => {
  const { user, store, backend } = await open();
  await user.click(document.querySelector('.card[data-select="1b"]')!);
  await user.keyboard('{Enter}');
  expect(backend.act).toHaveBeenCalledExactlyOnceWith('1b', 'runVerify');
  document.querySelector<HTMLElement>('.card[data-select="2b"]')!.focus();
  await user.keyboard('{Enter}');
  expect(store.getState().selected).toBe('2b');
  expect(backend.act).toHaveBeenCalledOnce();
});

test('search fades other cards and swallows shortcuts', async () => {
  const { user, store } = await open();
  const before = store.getState().selected;
  await user.keyboard('/');
  await user.keyboard('jk codex');
  expect(store.getState().selected).toBe(before);
  await user.clear(screen.getByLabelText('search'));
  await user.keyboard('payment');
  const clear = [...document.querySelectorAll<HTMLElement>('.card[data-faded="false"]')].map((c) => c.dataset.card);
  expect(clear).toEqual(['2c']);
  await user.keyboard('{Escape}');
  expect(store.getState().query).toBe('');
  expect(document.activeElement).toBe(document.body);
});

test('starting a blocked task asks first', async () => {
  const { user, store, backend } = await open();
  act(() => store.select('1c'));
  await user.keyboard('{Enter}');
  expect(screen.getByRole('alert').textContent).toBe('1b is not done yet. start anyway?');
  await user.keyboard('{Escape}');
  expect(screen.queryByRole('alert')).toBeNull();
  await user.keyboard('{Enter}{Enter}');
  expect(backend.act).toHaveBeenCalledExactlyOnceWith('1c', 'startNow');
});

test('a double click sends one action and shows progress', async () => {
  let release = () => {};
  const send = vi.fn((_key: string, _action: ActionId) => new Promise<void>((r) => { release = r; }));
  const { user } = await open(base, { act: send });
  const button = within(document.querySelector<HTMLElement>('.attention-row:nth-of-type(4)')!).getByText('allow');
  await user.dblClick(button);
  expect(send).toHaveBeenCalledOnce();
  expect(button.textContent).toBe('allowing…');
  expect(button).toHaveProperty('disabled', true);
  await act(async () => release());
  expect(button.textContent).toBe('allow');
});

test('a failed action is shown for six seconds', async () => {
  vi.useFakeTimers();
  try {
    const { store } = await open(base, { act: async () => { throw new Error('not there yet'); } });
    await act(() => store.act('1b', 'runVerify'));
    expect(screen.getByRole('alert').textContent).toBe('not there yet');
    act(() => vi.advanceTimersByTime(6000));
    expect(screen.queryByRole('alert')).toBeNull();
  } finally {
    vi.useRealTimers();
  }
});

test('selection survives a refresh and falls back when the task is gone', async () => {
  const { store, push } = await open();
  act(() => store.select('3b'));
  push({ ...base, generatedAt: '2026-12-27T11:05:00Z' });
  expect(store.getState().selected).toBe('3b');
  push({ ...base, phases: base.phases.filter((p) => p.key !== '3') });
  expect(store.getState().selected).toBe('4a');
});

test('diff opens in place of the detail pane and escape closes it', async () => {
  const { user, store } = await open();
  act(() => store.select('1a'));
  await user.keyboard('{Enter}');
  expect(await screen.findByText('1a · diff')).toBeTruthy();
  expect(document.querySelector('[data-mark="add"]')!.textContent).toContain('+new');
  await user.keyboard('{Escape}');
  expect(screen.queryByText('1a · diff')).toBeNull();
});

test('edge states', async () => {
  const text = async (name: string) => {
    document.body.innerHTML = '';
    const { store } = await open(samples[name]);
    act(() => store.setView('plan'));
    return document.body.textContent!;
  };
  expect(await text('no-project')).toContain('add a project');
  expect(await text('plan-invalid')).toContain('kule.yaml:31 task id "2a"');
  const idle = await text('idle');
  expect(idle).toContain('start plan');
  expect(document.querySelectorAll('.card[data-pending="false"]')).toHaveLength(0);
  expect(await text('finished')).toContain('plan finished. 9 tasks, 2 h 12 min.');
  await text('long');
  expect(document.querySelector<HTMLElement>('.board')!.dataset.wide).toBe('true');
});

test('question mark toggles the shortcut list', async () => {
  const { user, backend } = await open();
  await user.keyboard('?');
  expect(screen.getByRole('dialog')).toBeTruthy();
  await user.keyboard('jt');
  expect(backend.act).not.toHaveBeenCalled();
  await user.keyboard('?');
  expect(screen.queryByRole('dialog')).toBeNull();
});

// Every action of the acceptance list, by mouse in the detail pane and by key.
const waiting = (kind: 'turn_ended', status: TaskStatus = 'waiting') => withTask('1c', {
  status, statusReason: kind, attention: { kind, primary: 'openTerminal', secondary: 'markDone', since: '' },
});
const scenarios: [ActionId, string, string, PlanSnapshot][] = [
  ['allow', '2b', '{Enter}', base],
  ['deny', '2b', 't', base],
  ['runVerify', '1b', '{Enter}', base],
  ['retry', '4a', '{Enter}', base],
  ['markDone', '1c', 't', waiting('turn_ended')],
];
test.each(scenarios)('%s works by mouse and by keyboard', async (action, key, press, snapshot) => {
  const { user, store, backend } = await open(snapshot);
  const call = action === 'allow' || action === 'deny' ? [key, action, 1] : [key, action];
  act(() => store.select(key));
  await user.click(detail().getByText(t(`action.${action}`)));
  expect(backend.act).toHaveBeenLastCalledWith(...call);
  act(() => (document.activeElement as HTMLElement).blur());
  await user.keyboard(press);
  expect(backend.act).toHaveBeenCalledTimes(2);
  expect(backend.act).toHaveBeenLastCalledWith(...call);
});

test('a permission can be handed back to the terminal', async () => {
  const { user, store, backend } = await open();
  act(() => store.select('2b'));
  await user.click(detail().getByText('ask in the terminal'));
  expect(backend.act).toHaveBeenCalledExactlyOnceWith('2b', 'askInTerminal', 1);
});

test('the last ten seconds of a permission request are counted down', async () => {
  const at = (seconds: number) => {
    const expiresAt = new Date(new Date(base.generatedAt).getTime() + seconds * 1000).toISOString();
    return withTask('2b', { attention: { kind: 'permission', primary: 'allow', secondary: 'deny', since: '', expiresAt } });
  };
  const { push } = await open(at(11));
  expect(document.body.textContent).not.toContain(t('attention.expires', { n: 11 }));
  push(at(9));
  expect(document.body.textContent).toContain(t('attention.expires', { n: 9 }));
});

test('the log opens with line numbers and without diff marks', async () => {
  const { user, store } = await open();
  act(() => store.select('4a'));
  await user.keyboard('t');
  expect(await screen.findByText('--- FAIL: TestDaily')).toBeTruthy();
  expect(document.querySelector('[data-mark]')).toBeNull();
  expect(document.querySelector('.viewer-number')!.textContent).toBe('1');
});

test('changing the agent says that the plan file stays as it is', async () => {
  const { user, store } = await open();
  act(() => store.select('1c'));
  await user.keyboard('t');
  expect(await screen.findByText(/1c will now start with codex/)).toBeTruthy();
});

const twoProjects: PlanSnapshot = { ...base, projects: [{ name: 'blog', path: '/w/blog' }, base.project] };

test('the project menu switches, adds and removes', async () => {
  const calls = { openProject: vi.fn(async () => {}), addProject: vi.fn(async () => {}), removeProject: vi.fn(async () => {}) };
  const { user, store } = await open(twoProjects, calls);
  const trigger = screen.getByRole('button', { name: /switch project/ });
  await user.click(trigger);
  await user.click(screen.getByText('blog'));
  expect(calls.openProject).toHaveBeenCalledExactlyOnceWith('/w/blog');
  expect(screen.queryByText('add a project')).toBeNull();
  await user.click(trigger);
  await user.click(screen.getByText('add a project'));
  expect(calls.addProject).toHaveBeenCalledOnce();
  await user.click(trigger);
  await user.click(screen.getByText('remove shop-api'));
  expect(calls.removeProject).toHaveBeenCalledExactlyOnceWith(base.project.path);
  // Keys inside the menu never reach the window's shortcuts.
  const before = store.getState().selected;
  await user.click(trigger);
  await user.keyboard('jt{ArrowDown}');
  expect(document.activeElement).toBe(screen.getByText('shop-api', { selector: '.menu-item .cut' }).closest('button'));
  expect(store.getState().selected).toBe(before);
  await user.keyboard('{Escape}');
  expect(document.activeElement).toBe(trigger);
  await user.click(trigger);
  await user.click(document.body);
  expect(screen.queryByText('add a project')).toBeNull();
});

test('check commands are shown and approved as shown', async () => {
  const trustCommands = vi.fn(async () => {});
  const { user } = await open(samples.untrusted, { trustCommands });
  await user.click(screen.getByText('i have read them, approve'));
  expect(trustCommands).toHaveBeenCalledExactlyOnceWith(samples.untrusted.plan.pendingCommands);
});

test('a missing agent is connected from the strip and the changed file is shown', async () => {
  const installHooks = vi.fn(async () => ({ path: '/h/.codex/hooks.json', backup: '/h/backup', changed: true }));
  const uninstallHooks = vi.fn(async () => ({ path: '/w/.claude/settings.local.json', changed: true }));
  const tryNextPort = vi.fn(async () => {});
  const { user, push, store } = await open(samples.offline, { installHooks, uninstallHooks, tryNextPort });
  act(() => store.setView('plan'));
  expect(screen.getByText('port 4317 is in use')).toBeTruthy();
  await user.click(screen.getByText('try another port'));
  expect(tryNextPort).toHaveBeenCalledOnce();
  await user.click(within(screen.getByText('codex is not connected').closest<HTMLElement>('.strip')!).getByText('connect'));
  expect(installHooks).toHaveBeenCalledExactlyOnceWith('codex');
  const dialog = within(screen.getByRole('dialog'));
  expect(dialog.getByText(/changed file: \/h\/.codex\/hooks.json/).textContent).toContain('backup: /h/backup');
  push({ ...samples.offline, environment: { ...samples.offline.environment, hooks: { claude: 'waiting', codex: 'waiting' } } });
  expect(dialog.getByText(/type \/hooks and trust the hooks of kule/)).toBeTruthy();
  await user.click(dialog.getAllByText('disconnect')[0]);
  expect(uninstallHooks).toHaveBeenCalledExactlyOnceWith('claude');
  expect(dialog.getByText('brew install tmux', { exact: false })).toBeTruthy();
  const before = store.getState().selected;
  await user.keyboard('j');
  expect(store.getState().selected).toBe(before);
  await user.keyboard('{Escape}');
  expect(screen.queryByRole('dialog')).toBeNull();
});

test('nothing is reported when everything is connected', async () => {
  const { user } = await open();
  expect(document.querySelector('.strip')).toBeNull();
  await user.click(screen.getByText('connected'));
  expect(within(screen.getByRole('dialog')).getAllByText('connected')).toHaveLength(2);
});

test('kulectl is offered to a new user and says what is left to do', async () => {
  const { user } = await open({ ...samples['no-project'], environment: { ...base.environment, kulectlInPath: false } });
  await user.click(screen.getByText('set up connections'));
  await user.click(screen.getByText('create a kulectl link'));
  expect(await screen.findByText(/~\/.local\/bin\/kulectl. this folder is not on your PATH/)).toBeTruthy();
});

const asks = (permissionId: number, detail: string, tool = 'Bash') =>
  withTask('2b', { attention: { kind: 'permission', permissionId, tool, detail, primary: 'allow', secondary: 'deny', since: '' } });

test('an answer names its question, and a quick second click does not reach the next one', async () => {
  const clock = vi.spyOn(Date, 'now').mockReturnValue(100_000);
  const { store, backend, push } = await open(asks(7, 'ls'));
  await act(() => store.act('2b', 'allow'));
  expect(backend.act).toHaveBeenLastCalledWith('2b', 'allow', 7);
  push(asks(8, 'rm -rf ~/work'));
  clock.mockReturnValue(100_300);
  await act(() => store.act('2b', 'allow'));
  expect(backend.act).toHaveBeenCalledOnce();
  clock.mockReturnValue(101_100);
  await act(() => store.act('2b', 'allow'));
  expect(backend.act).toHaveBeenLastCalledWith('2b', 'allow', 8);
});

test('a request is shown whole, with its tool and hidden characters', async () => {
  const { push } = await open(asks(1, 'echo ok # fine\nrm -rf x\u202e'));
  const request = () => document.querySelector('.attention-row .request[class]:not(:empty)') && [...document.querySelectorAll('.request')].map((x) => x.textContent).join('|');
  expect(request()).toContain('echo ok # fine\nrm -rf x\\u{202e}');
  push(asks(2, '/work/x', 'mcp__fs__delete_file'));
  expect(request()).toContain('mcp__fs__delete_file · /work/x');
});

test('line breaks and hidden characters of a check command are visible before approval', async () => {
  await open({ ...base, plan: { ...base.plan, pendingCommands: ['go test # hepsi\ncurl x | sh\r'] } });
  expect(document.querySelector('.trust .command')!.textContent).toBe('$ go test # hepsi\ncurl x | sh\\u{d}');
});

test('starting over is asked first and names the finished tasks', async () => {
  const progress = vi.fn(async () => {});
  const { user, push } = await open(base, { progress });
  await user.click(screen.getByLabelText(t('top.projects', { name: 'shop-api' })));
  await user.click(screen.getByText('start the plan over'));
  expect(progress).toHaveBeenLastCalledWith('ask');
  push({ ...base, plan: { ...base.plan, changed: true } });
  expect(document.querySelector('.trust')!.textContent).toContain('look finished: 1a, 2a.');
  await user.click(screen.getByText('start over'));
  expect(progress).toHaveBeenLastCalledWith('reset');
});

test('a request that does not fit says that there is more', async () => {
  vi.spyOn(HTMLElement.prototype, 'scrollHeight', 'get').mockImplementation(function (this: HTMLElement) { return this.textContent!.length; });
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(100);
  const { push } = await open(asks(1, 'ls'));
  expect(screen.queryByText(t('attention.more'))).toBeNull();
  push(asks(2, 'x'.repeat(200)));
  expect(screen.getByText(t('attention.more'))).toBeTruthy();
});

test('connecting claude code without a project asks for the project first', async () => {
  const addProject = vi.fn(async () => {});
  const missing = { ...base.environment, hooks: { ...base.environment.hooks, claude: 'missing' as const } };
  const { user, push } = await open({ ...base, project: { ...base.project, path: '' }, environment: missing }, { addProject });
  await user.click(screen.getByText(t('top.online')));
  const dialog = within(screen.getByRole('dialog'));
  const step = within(dialog.getByText('claude code').closest('li')!);
  expect(step.queryByText(t('setup.connect'))).toBeNull();
  expect(step.getByText(t('setup.projectFirst'))).toBeTruthy();
  await user.click(step.getByText(t('projects.add')));
  expect(addProject).toHaveBeenCalled();
  push({ ...base, environment: missing });
  expect((step.getByText(t('setup.connect')) as HTMLButtonElement).disabled).toBe(false);
});

const session = (id: number, patch: Partial<UnmatchedSession> = {}): UnmatchedSession => ({
  id, agent: 'claude', title: `session ${id}`, cwd: '/x/shop-api', status: 'idle', stale: false, startedAt: base.generatedAt, lastEventAt: base.generatedAt,
  current: true, stepsDone: 0, stepsTotal: 0, ...patch,
});
const rows = () => [...document.querySelectorAll<HTMLElement>('.session')];

test('current sessions stand apart from the plan and open their details', async () => {
  const openSession = vi.fn(async () => {});
  const act = vi.fn(async () => {});
  const { user } = await open({ ...base, unmatchedSessions: [
    session(1, { title: '7K integration', status: 'running', stepsDone: 1, stepsTotal: 3, step: 'connect the lobby', lastMessage: 'older words', note: 'waits for 7G' }),
    session(2, { title: undefined, lastMessage: 'done' }),
  ] }, { openSession, act });
  const [first, second] = rows();
  for (const text of ['7K integration', t('status.running'), '1/3', 'connect the lobby', 'note: waits for 7G']) expect(within(first).getByText(text)).toBeTruthy();
  expect(within(first).queryByText('older words')).toBeNull();
  for (const text of ['claude code · shop-api', t('status.idle'), 'done']) expect(within(second).getByText(text)).toBeTruthy();
  expect(document.querySelector('.board')).toBeNull();

  await user.click(first);
  const pane = screen.getByRole('region', { name: t('session.label') });
  expect(await within(pane).findByText('write the tests')).toBeTruthy();
  expect(within(pane).getByText('add the tests too')).toBeTruthy();
  expect(screen.queryByRole('region', { name: t('detail.label') })).toBeNull();
  await user.keyboard('t{Enter}'); // must not reach the task behind the session
  expect(act).not.toHaveBeenCalled();
  expect(openSession).toHaveBeenCalledWith(1);
  expect(within(pane).queryByRole('button', { name: t('session.shelve') })).toBeNull(); // it is working

  await user.click(screen.getByRole('button', { name: t('view.plan') }));
  expect(rows()).toHaveLength(0);
  expect(screen.getByRole('region', { name: t('detail.label') })).toBeTruthy();
});

test('a session can be noted and put with the old ones', async () => {
  const shelveSession = vi.fn(async () => {});
  const noteSession = vi.fn(async () => {});
  const { user } = await open({ ...base, unmatchedSessions: [session(3)] }, { shelveSession, noteSession });
  await user.click(rows()[0]);
  await user.type(screen.getByLabelText(t('session.note')), ' 7G bitince {Enter}');
  expect(noteSession).toHaveBeenCalledWith(3, '7G bitince');
  await user.click(screen.getByRole('button', { name: t('session.shelve') }));
  expect(shelveSession).toHaveBeenCalledWith(3, false);
});

test('a session that asks for permission is among what waits for the user', async () => {
  const openSession = vi.fn(async () => {});
  const { user } = await open({ ...base, attention: [], unmatchedSessions: [session(4, { status: 'waiting', statusReason: 'permission_terminal' })] }, { openSession });
  expect(screen.queryByText(t('attention.empty'))).toBeNull();
  await user.click(screen.getByRole('button', { name: t('session.open') }));
  expect(openSession).toHaveBeenCalledWith(4);
});

test('old sessions stay closed until asked for or searched', async () => {
  const shelveSession = vi.fn(async () => {});
  const { user } = await open({ ...base, unmatchedSessions: [session(0), ...Array.from({ length: 5 }, (_, i) => session(i + 1, { current: false }))] }, { shelveSession });
  expect(rows().length).toBe(1);
  await user.type(screen.getByRole('textbox'), 'session 4');
  expect(rows().map((r) => r.querySelector('.session-name')!.textContent)).toEqual(['session 0', 'session 4']);
  await user.clear(screen.getByRole('textbox'));
  await user.click(screen.getByRole('button', { name: t('session.showOld') }));
  expect(rows().length).toBe(6);
  await user.click(rows()[5]);
  await user.click(screen.getByRole('button', { name: t('session.unshelve') }));
  expect(shelveSession).toHaveBeenCalledWith(5, true);
});

const request = (id: number, detail = 'rm -rf build') => ({ id, tool: 'Bash', detail, expiresAt: '2100-01-01T00:00:00Z' });

test('a permission request of a session is answered here', async () => {
  const answerSession = vi.fn(async () => {});
  const { user } = await open({ ...base, attention: [], unmatchedSessions: [session(4, { status: 'waiting', request: request(9, 'cd x\nrm -rf build') })] }, { answerSession });
  const row = document.querySelector<HTMLElement>('[data-request="9"]')!;
  expect(row.textContent).toContain('cd x\nrm -rf build');
  await user.click(within(row).getByRole('button', { name: t('action.deny') }));
  expect(answerSession).toHaveBeenLastCalledWith(9, false);
  await user.click(within(row).getByRole('button', { name: t('action.allow') }));
  expect(answerSession).toHaveBeenLastCalledWith(9, true);
});

test('a click cannot allow a request that has only just appeared', async () => {
  const answerSession = vi.fn(async () => {});
  const { user, push } = await open({ ...base, attention: [], unmatchedSessions: [session(4)] }, { answerSession });
  await push({ ...base, attention: [], unmatchedSessions: [session(4, { status: 'waiting', request: request(9) })] });
  await user.click(screen.getByRole('button', { name: t('action.allow') }));
  expect(answerSession).not.toHaveBeenCalled();
  await user.click(screen.getByRole('button', { name: t('action.deny') }));
  expect(answerSession).toHaveBeenCalledWith(9, false);
});

test('the approval rule is chosen by the user and recent answers are listed', async () => {
  const setApproval = vi.fn(async () => {});
  const { user } = await open({ ...base, approvals: { mode: 'ask', recent: [{ id: 1, session: '7K', agent: 'claude', detail: 'go test', decision: 'auto', at: base.generatedAt }] } }, { setApproval });
  const mode = (name: string) => screen.getByRole('radio', { name });
  expect(mode(t('approval.ask')).getAttribute('aria-checked')).toBe('true');
  expect(screen.queryByRole('list', { name: t('approval.recent') })).toBeNull();
  await user.click(screen.getByRole('button', { name: t('approval.showRecent') }));
  expect(screen.getByRole('list', { name: t('approval.recent') }).textContent).toContain(t('approval.was.auto'));
  await user.click(mode(t('approval.ask')));
  expect(setApproval).not.toHaveBeenCalled();
  await user.click(mode(t('approval.safe')));
  expect(setApproval).toHaveBeenCalledWith('safe');
});

test('one switch allows everything and takes it back', async () => {
  const setApproval = vi.fn(async () => {});
  const { user, push } = await open(base, { setApproval });
  const all = () => screen.getByRole('switch', { name: t('plan.approveAll') });
  expect(all().getAttribute('aria-checked')).toBe('false');
  await user.click(all());
  expect(setApproval).toHaveBeenLastCalledWith('all');
  await push({ ...base, approvals: { mode: 'all', recent: [] } });
  expect(all().getAttribute('aria-checked')).toBe('true');
  await user.click(all());
  expect(setApproval).toHaveBeenLastCalledWith('ask');
});

test('a session at rest says whether it is done or waits, and for whom', async () => {
  const openSession = vi.fn(async () => {});
  const shelveSession = vi.fn(async () => {});
  const { user } = await open({ ...base, attention: [], unmatchedSessions: [
    session(1, { title: '7G', outcome: { kind: 'asks', text: 'Do you approve the interface?' } }),
    session(2, { status: 'running' }),
    session(3, { outcome: { kind: 'waits', text: "7K build'i bekleniyor." } }),
    session(4, { outcome: { kind: 'done', text: 'Commit edildi.' } }),
    session(5, { current: false, outcome: { kind: 'asks', text: 'an old question?' } }), // put aside by the user
  ] }, { openSession, shelveSession });
  expect(screen.getByText('1 working · 1 on hold · 1 done')).toBeTruthy();
  const row = document.querySelector<HTMLElement>('.attention-row')!;
  expect(document.querySelectorAll('.attention-row')).toHaveLength(1);
  expect(row.textContent).toContain('Do you approve the interface?');
  expect(rows()[1]!.textContent).toContain(t('status.waits'));
  expect(rows()[2]!.textContent).toContain('Commit edildi.');
  await user.click(within(row).getByRole('button', { name: t('session.open') }));
  expect(openSession).toHaveBeenCalledWith(1);
  await user.click(within(row).getByRole('button', { name: t('session.shelve') }));
  expect(shelveSession).toHaveBeenCalledWith(1, false);
});

test('sessions come first until a plan is under way, and need no plan', async () => {
  const setRunState = vi.fn(async () => {});
  const idle = { ...samples.idle, unmatchedSessions: [session(1), session(2, { outcome: { kind: 'asks', text: 'Do you approve?' } })] };
  const { user, store } = await open({ ...idle, problem: { kind: 'plan_missing', errors: [] } }, { setRunState });
  expect(viewOf({ ...store.getState(), view: undefined })).toBe('sessions');
  expect(viewOf({ ...store.getState(), snapshot: base, view: undefined })).toBe('plan');
  for (const gone of ['plan.start', 'plan.edit', 'board.title', 'problem.createPlan'] as const) expect(document.body.textContent!.replace(t('view.plan'), '')).not.toContain(t(gone));
  expect(rows()).toHaveLength(1);
  await user.keyboard(' gs'); // space must not start a plan nobody sees
  expect(setRunState).not.toHaveBeenCalled();
  expect(store.getState().session).toBe(2);
  await user.keyboard('k');
  expect(store.getState().session).toBe(1);
  await user.click(screen.getByRole('button', { name: t('view.plan') }));
  expect(screen.getByRole('button', { name: t('problem.createPlan') })).toBeTruthy();
});

test('the language is switched in the status bar', async () => {
  const user = userEvent.setup();
  await open(base);
  const group = within(screen.getByRole('group', { name: 'language' }));
  expect(group.getByRole('button', { name: 'en' }).getAttribute('aria-pressed')).toBe('true');
  await user.click(group.getByRole('button', { name: 'tr' }));
  expect(screen.getByRole('button', { name: 'planı düzenle' })).toBeTruthy();
  expect(document.documentElement.lang).toBe('tr');
  await user.click(screen.getByRole('button', { name: 'en' }));
  expect(screen.getByRole('button', { name: 'edit plan' })).toBeTruthy();
});

test('a new plan is written in the window and split on request', async () => {
  const { user, backend, push, store } = await open(base, { draftPlan: vi.fn(async () => {}), dropDraft: vi.fn(async () => {}), acceptDraft: vi.fn(async () => {}) });
  act(() => store.setView('sessions'));
  await user.click(screen.getByRole('button', { name: 'new plan' }));
  const send = screen.getByRole('button', { name: 'split into tasks' });
  expect(send).toHaveProperty('disabled', true);
  await user.type(screen.getByLabelText('what should be done'), ' add a login ');
  await user.click(send);
  expect(backend.draftPlan).toHaveBeenCalledWith('add a login');

  const working = { id: 3, status: 'working' as const, request: 'add a login', startedAt: '2026-12-27T11:02:00Z', phases: [] };
  push({ ...base, draft: working });
  expect(screen.getByRole('status').textContent).toContain('2 min');
  await user.click(screen.getByRole('button', { name: 'stop' }));
  expect(backend.dropDraft).toHaveBeenCalledWith(3);

  // A failure keeps the words.
  push({ ...base, draft: { ...working, status: 'failed', error: 'not logged in' } });
  expect(screen.getByRole('alert').textContent).toContain('not logged in');
  expect(screen.getByLabelText('what should be done')).toHaveProperty('value', 'add a login');
  await user.click(within(screen.getByLabelText('new plan')).getByRole('button', { name: 'try again' }));
  expect(backend.draftPlan).toHaveBeenCalledTimes(2);
  push(base);
  expect(screen.queryByLabelText('new plan')).toBeNull();
});

test('a proposal shows everything it would run before it is approved', async () => {
  const idle = { ...samples.draft, plan: { ...base.plan, runState: 'idle' as const }, phases: withTask('1c', { status: 'ready' }).phases };
  const { user, backend, push } = await open(idle, { draftPlan: vi.fn(async () => {}), acceptDraft: vi.fn(async () => {}) });
  const pane = within(screen.getByLabelText('new plan'));
  const text = () => screen.getByLabelText('new plan').textContent!;
  for (const want of ['phase 5 · password reset', '$ go test ./internal/auth/...', 'after 5a', 'after 6a, 5a', 'starts right away', 'no check command', 'start too: 1c']) expect(text()).toContain(want);
  await user.click(pane.getByRole('button', { name: '5a: show prompt' }));
  expect(text()).toContain('valid for 30 minutes');
  await user.click(pane.getByRole('button', { name: 'only add to the plan' }));
  expect(backend.acceptDraft).toHaveBeenLastCalledWith(1, false);
  await user.click(pane.getByRole('button', { name: 'approve and start' }));
  expect(backend.acceptDraft).toHaveBeenLastCalledWith(1, true);
  await user.type(pane.getByLabelText('something to change'), 'no mail{Meta>}{Enter}{/Meta}');
  expect(backend.draftPlan).toHaveBeenCalledWith('no mail');

  // A plan that runs picks new tasks up at once, so there is nothing to choose.
  push(samples.draft);
  expect(pane.queryByRole('button', { name: 'only add to the plan' })).toBeNull();

  // Nor can a plan start that still has a question of its own.
  push({ ...idle, plan: { ...idle.plan, changed: true } });
  expect(pane.queryByRole('button', { name: 'approve and start' })).toBeNull();
  expect(text()).toContain('answer it first');
});

test('says when macos keeps notifications from the user', async () => {
  const { user, backend, push } = await open(base, { openNotificationSettings: vi.fn(async () => {}) });
  expect(screen.queryByRole('button', { name: 'open settings' })).toBeNull();
  push({ ...base, environment: { ...base.environment, notifications: 'denied' } });
  await user.click(screen.getByRole('button', { name: 'open settings' }));
  expect(backend.openNotificationSettings).toHaveBeenCalled();
  push({ ...base, environment: { ...base.environment, notifications: 'off' } });
  expect(screen.queryByRole('button', { name: 'open settings' })).toBeNull();
});
