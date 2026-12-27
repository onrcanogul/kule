import { useEffect, useState, useSyncExternalStore } from 'react';
import type { Backend } from './backend';
import { setLanguage, t } from './i18n';
import { findSession, needsUser, sessionKey } from './lib/sessions';
import { agentLabel } from './lib/status';
import { actionsFor, allTasks, findTask } from './lib/tasks';
import type { ActionId, AgentName, HookChange, KulectlLink, PlanSnapshot, TaskView } from './types/snapshot';

export interface Viewer {
  taskKey: string;
  kind: 'diff' | 'log';
  text: string;
}

export type View = 'sessions' | 'plan';

export interface UiState {
  snapshot?: PlanSnapshot;
  selected?: string;
  session?: number; // a session looked at instead of the selected task
  view?: View; // what the user chose; see viewOf
  query: string;
  busy: Record<string, ActionId>; // task or session key -> action in flight
  confirm?: string; // blocked task waiting for a "start anyway" answer
  viewer?: Viewer;
  drafting: boolean; // the empty form for a new plan is open
  help: boolean;
  setup: boolean;
  connecting?: AgentName;
  hookChanges: Partial<Record<AgentName, HookChange>>; // shown in the setup pane
  kulectlLink?: KulectlLink;
  error?: string;
  notice?: string;
}

const MESSAGE_MS = 6000;
const UNREAD_MS = 1000; // a click this soon after a question appeared was meant for something else

// viewOf is the screen shown: the user's choice, else the plan while there is
// one under way.
export function viewOf(state: UiState): View {
  return state.view ?? (state.snapshot?.plan.startedAt ? 'plan' : 'sessions');
}

export type Store = ReturnType<typeof createStore>;

// createStore is the single source of UI state: the latest snapshot plus what
// the user is looking at.
export function createStore(backend: Backend) {
  let state: UiState = { query: '', busy: {}, drafting: false, help: false, setup: false, hookChanges: {} };
  const listeners = new Set<() => void>();
  const replacedAt: Record<string, number> = {}; // task or session key -> when its question appeared
  let messageTimer: ReturnType<typeof setTimeout> | undefined;

  const set = (patch: Partial<UiState>) => {
    state = { ...state, ...patch };
    listeners.forEach((fn) => fn());
  };

  const receive = (snapshot: PlanSnapshot) => {
    setLanguage(snapshot.language);
    for (const { key, attention } of allTasks(snapshot)) {
      const before = state.snapshot && findTask(state.snapshot, key)?.attention?.permissionId;
      if (state.snapshot && attention?.permissionId && before !== attention.permissionId) replacedAt[key] = Date.now();
    }
    for (const { id, request } of snapshot.unmatchedSessions) {
      if (state.snapshot && request && findSession(state.snapshot, id)?.request?.id !== request.id) replacedAt[sessionKey(id)] = Date.now();
    }
    const sameProject = state.snapshot?.project.path === snapshot.project.path;
    const keep = sameProject && findTask(snapshot, state.selected);
    const selected = keep ? state.selected : (snapshot.attention[0] ?? allTasks(snapshot)[0]?.key);
    const viewer = state.viewer && sameProject && findTask(snapshot, state.viewer.taskKey) ? state.viewer : undefined;
    const confirm = state.confirm && findTask(snapshot, state.confirm)?.status === 'blocked' ? state.confirm : undefined;
    const session = sameProject && findSession(snapshot, state.session) ? state.session : undefined;
    // Once there is a proposal the form belongs to it, and goes away with it.
    const drafting = state.drafting && sameProject && !snapshot.draft;
    set({ snapshot, selected, session, viewer, confirm, drafting });
  };

  const message = (patch: Pick<UiState, 'error' | 'notice'>) => {
    clearTimeout(messageTimer);
    set({ error: undefined, notice: undefined, ...patch });
    messageTimer = setTimeout(() => set({ error: undefined, notice: undefined }), MESSAGE_MS);
  };
  const fail = (err: unknown) => message({ error: err instanceof Error ? err.message : String(err) });

  const run = async <T,>(work: Promise<T>): Promise<T | undefined> => {
    try {
      return await work;
    } catch (err) {
      fail(err);
      return undefined;
    }
  };

  const store = {
    backend,
    getState: () => state,
    subscribe(fn: () => void) {
      listeners.add(fn);
      return () => {
        listeners.delete(fn);
      };
    },
    connect() {
      const off = [
        backend.onSnapshot(receive),
        backend.onSelect((key, action, session) => {
          if (session) return store.selectSession(session);
          if (!key && state.snapshot?.draft) return store.setView('plan');
          store.select(key);
          if (action) void store.act(key, action);
        }),
      ];
      void run(backend.getSnapshot().then(receive));
      return () => off.forEach((fn) => fn());
    },
    run,
    notify: (notice: string | undefined) => notice && message({ notice }),
    select(key: string) {
      if (state.snapshot && !findTask(state.snapshot, key)) return;
      set({ view: 'plan', selected: key, session: undefined, confirm: undefined, viewer: key === state.selected ? state.viewer : undefined });
    },
    setView: (view: View) => set({ view, session: undefined, confirm: undefined, viewer: undefined }),
    openDraft: () => set({ view: 'plan', session: undefined, confirm: undefined, viewer: undefined, drafting: true }),
    closeDraft() {
      set({ drafting: false });
      const id = state.snapshot?.draft?.id;
      return id === undefined ? undefined : run(backend.dropDraft(id));
    },
    selectSession: (id: number) => set({ view: 'sessions', session: id, confirm: undefined, viewer: undefined }),
    openSession: (id: number) => run(backend.openSession(id)),
    async answerSession(id: number, allow: boolean) {
      const key = sessionKey(id);
      const request = findSession(state.snapshot, id)?.request;
      if (!request || state.busy[key] || (allow && Date.now() - (replacedAt[key] ?? 0) < UNREAD_MS)) return;
      set({ busy: { ...state.busy, [key]: allow ? 'allow' : 'deny' } });
      await run(backend.answerSession(request.id, allow));
      const { [key]: _, ...busy } = state.busy;
      set({ busy });
    },
    search: (query: string) => set({ query }),
    toggleHelp: (help = !state.help) => set({ help }),
    toggleSetup: (setup = !state.setup) => set({ setup, hookChanges: setup ? state.hookChanges : {} }),
    connectAgent: (agent: AgentName) => changeHooks(agent, backend.installHooks),
    disconnectAgent: (agent: AgentName) => changeHooks(agent, backend.uninstallHooks),
    linkKulectl: async () => set({ kulectlLink: await run(backend.linkKulectl()) }),
    closeViewer: () => set({ viewer: undefined }),
    cancelConfirm: () => set({ confirm: undefined }),

    // act sends one action. A second click while the first is in flight is dropped.
    async act(key: string, action: ActionId, confirmed = false) {
      if (state.busy[key]) return;
      const task = state.snapshot && findTask(state.snapshot, key);
      if (!task) return;
      if (action === 'startNow' && task.status === 'blocked' && !confirmed) {
        set({ selected: key, session: undefined, confirm: key });
        return;
      }
      if (action === 'allow' && Date.now() - (replacedAt[key] ?? 0) < UNREAD_MS) return;
      set({ busy: { ...state.busy, [key]: action }, confirm: undefined });
      try {
        if (action === 'openDiff' || action === 'openLog') {
          const kind = action === 'openDiff' ? 'diff' : 'log';
          const text = await backend.getTaskText(key, kind);
          set({ selected: key, session: undefined, viewer: { taskKey: key, kind, text } });
        } else {
          const answers = action === 'allow' || action === 'deny' || action === 'askInTerminal';
          await (answers ? backend.act(key, action, task.attention?.permissionId) : backend.act(key, action));
          if (action === 'changeAgent') {
            const agent = task.agent === 'claude' ? 'codex' : 'claude';
            message({ notice: t('notice.agentChanged', { key, agent: agentLabel(agent) }) });
          }
        }
      } catch (err) {
        fail(err);
      } finally {
        const { [key]: _, ...busy } = state.busy;
        set({ busy });
      }
    },
    actSelected(slot: 'primary' | 'secondary') {
      const session = findSession(state.snapshot, state.session);
      if (session) return slot === 'primary' && session.agent === 'claude' ? store.openSession(session.id) : undefined;
      const task = selectedTask(state);
      if (!task || viewOf(state) === 'sessions') return;
      if (state.confirm === task.key && slot === 'primary') return store.act(task.key, 'startNow', true);
      return store.act(task.key, actionsFor(task)[slot]);
    },
    toggleRun() {
      const plan = state.snapshot?.plan;
      if (!plan || plan.totalCount === 0 || plan.finishedAt) return;
      return run(backend.setRunState(plan.runState === 'running' ? 'paused' : 'running'));
    },

    // move steps through what the view lists: sessions, or tasks in phase order.
    // moveInRow stays inside a phase.
    move(step: 1 | -1) {
      if (viewOf(state) === 'sessions') {
        const list = state.snapshot?.unmatchedSessions.filter((x) => x.current) ?? [];
        const next = list[list.findIndex((x) => x.id === state.session) + step] ?? (state.session === undefined ? list[0] : undefined);
        if (next) store.selectSession(next.id);
        return;
      }
      if (state.snapshot) stepWithin(allTasks(state.snapshot), step);
    },
    moveInRow(step: 1 | -1) {
      if (viewOf(state) === 'sessions') return;
      const phase = state.snapshot?.phases.find((p) => p.tasks.some((x) => x.key === state.selected));
      if (phase) stepWithin(phase.tasks, step);
    },
    goToAttention() {
      const first = state.snapshot?.attention[0];
      const asking = state.snapshot?.unmatchedSessions.find(needsUser);
      if (asking && (viewOf(state) === 'sessions' || !first)) store.selectSession(asking.id);
      else if (first) store.select(first);
    },
  };

  // changeHooks opens the setup pane, where the touched files are listed.
  async function changeHooks(agent: AgentName, change: (agent: AgentName) => Promise<HookChange>) {
    if (state.connecting) return;
    set({ connecting: agent, setup: true });
    const result = await run(change(agent));
    set({ connecting: undefined, hookChanges: { ...state.hookChanges, [agent]: result } });
  }

  function stepWithin(tasks: TaskView[], step: 1 | -1) {
    const next = tasks[tasks.findIndex((x) => x.key === state.selected) + step];
    if (next) store.select(next.key);
  }
  return store;
}

export function selectedTask(state: UiState): TaskView | undefined {
  return state.snapshot && findTask(state.snapshot, state.selected);
}

export function useStore(store: Store): UiState {
  return useSyncExternalStore(store.subscribe, store.getState);
}

// useNow re-renders often enough for elapsed times: every 30 s, or every
// second while a permission request is counting down.
export function useNow(snapshot: PlanSnapshot | undefined, fixed?: Date): Date {
  const [now, setNow] = useState(() => new Date());
  const counting = !!snapshot && (allTasks(snapshot).some((x) => x.attention?.expiresAt) || snapshot.unmatchedSessions.some((x) => x.request));
  useEffect(() => {
    setNow(new Date());
    const timer = setInterval(() => setNow(new Date()), counting ? 1000 : 30_000);
    return () => clearInterval(timer);
  }, [counting, snapshot]);
  return fixed ?? now;
}
