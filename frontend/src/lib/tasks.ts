import { t, tr, type TextKey } from '../i18n/tr';
import type { ActionId, PhaseView, PlanSnapshot, TaskEvent, TaskView } from '../types/snapshot';
import { agentLabel } from './status';
import { visible } from './text';
import { clock, duration } from './time';

export function allTasks(snap: PlanSnapshot): TaskView[] {
  return snap.phases.flatMap((p) => p.tasks);
}

export function findTask(snap: PlanSnapshot, key: string | undefined): TaskView | undefined {
  return allTasks(snap).find((x) => x.key === key);
}

export function phaseOf(snap: PlanSnapshot, key: string): PhaseView | undefined {
  return snap.phases.find((p) => p.tasks.some((x) => x.key === key));
}

export interface TaskActions {
  primary: ActionId;
  secondary: ActionId;
  extra: ActionId[];
}

// actionsFor is the button table in docs/06-arayuz.md. Attention rows get their
// pair from the backend; the rest follows from the status.
export function actionsFor(task: TaskView): TaskActions {
  const a = task.attention;
  if (a) {
    const extra: Record<typeof a.kind, ActionId[]> = {
      permission: ['askInTerminal'],
      permission_terminal: [],
      turn_ended: task.verifyCmd ? ['runVerify'] : [],
      session_closed: task.verifyCmd ? ['runVerify'] : [],
      no_signal: [],
      review: ['markDone', 'openTerminal'],
      failed: ['openDiff', 'markDone'],
    };
    const { primary, secondary } = a;
    return { primary, secondary, extra: extra[a.kind].filter((x) => x !== primary && x !== secondary) };
  }
  switch (task.status) {
    case 'done':
      return { primary: 'openDiff', secondary: 'rerun', extra: [] };
    case 'blocked':
    case 'queued':
    case 'ready':
      if (task.statusReason !== 'launching') return { primary: 'startNow', secondary: 'changeAgent', extra: [] };
  }
  return { primary: 'openTerminal', secondary: 'stop', extra: [] };
}

export function attentionSentence(task: TaskView): string {
  const a = task.attention;
  if (!a) return '';
  const agent = agentLabel(task.agent);
  if (a.kind === 'failed' && !a.detail) return t('attention.failedPlain');
  let detail = a.detail || t('attention.toolPlain');
  if (a.kind.startsWith('permission')) {
    detail = visible(detail);
    if (a.tool && !SHELL_TOOLS.includes(a.tool)) detail = `${a.tool} · ${detail}`;
  }
  return t(`attention.${a.kind}`, { agent, detail });
}

// whenText is the short time on cards: a clock for finished work, otherwise
// the time spent in the current status.
export function whenText(task: TaskView, now: Date): string {
  if (!task.since) return '';
  return task.status === 'done' ? clock(task.since, now) : duration(task.since, now);
}

export function cardMeta(task: TaskView, now: Date): string {
  if (task.status === 'blocked' && task.waitingFor) return t('card.waitingFor', { key: task.waitingFor });
  const agent = agentLabel(task.agent);
  if (task.statusReason === 'stopped') return t('card.meta', { agent, when: t('card.stopped') });
  if (task.statusReason === 'launch_failed') return t('card.meta', { agent, when: t('card.launchFailed') });
  if (task.status === 'ready' || task.status === 'queued' || !task.since) return agent;
  return t('card.meta', { agent, when: whenText(task, now) });
}

const EDIT_TOOLS = ['Edit', 'Write', 'MultiEdit', 'NotebookEdit', 'apply_patch'];
const SHELL_TOOLS = ['Bash', 'shell', 'local_shell', 'exec_command'];

export function eventText(ev: TaskEvent): string {
  if (ev.kind === 'tool_used') {
    if (EDIT_TOOLS.includes(ev.summary)) return t('event.toolEdit');
    if (SHELL_TOOLS.includes(ev.summary)) return t('event.toolShell');
  }
  if (ev.kind === 'user_action' && `action.${ev.summary}` in tr) {
    return t('event.user_action', { summary: t(`action.${ev.summary}` as TextKey) });
  }
  const key = `event.${ev.kind}`;
  return key in tr ? t(key as TextKey, { summary: ev.summary }) : ev.kind;
}

export function matches(task: TaskView, query: string): boolean {
  const q = query.trim().toLocaleLowerCase('tr');
  if (!q) return true;
  return [task.key, task.title, agentLabel(task.agent), task.branch ?? '']
    .some((field) => field.toLocaleLowerCase('tr').includes(q));
}

// isRunning covers everything that is moving without the user.
export function isRunning(task: TaskView): boolean {
  return task.status === 'running' || task.status === 'verifying' || task.statusReason === 'launching';
}

export function counts(snap: PlanSnapshot) {
  const tasks = allTasks(snap);
  const running = tasks.filter(isRunning).length;
  const attention = snap.attention.length;
  const done = snap.plan.doneCount;
  return { total: tasks.length, done, attention, running, waiting: tasks.length - done - attention - running };
}

// openRequests lists the ids of permission requests that can be answered here.
export function openRequests(snapshot: PlanSnapshot): number[] {
  return [...allTasks(snapshot).map((x) => x.attention?.permissionId), ...snapshot.unmatchedSessions.map((x) => x.request?.id)].filter((x) => x !== undefined);
}
