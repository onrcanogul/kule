import { t, type TextKey } from '../i18n/tr';
import type { AgentName, TaskEvent, TaskStatus, TaskView } from '../types/snapshot';
import { duration } from './time';

export type Shape = 'disc' | 'pulse' | 'square' | 'ring';

interface Look {
  shape: Shape;
  color: string; // marker colour
  text: string; // label colour
  label: TextKey;
}

type SessionStatus = 'idle' | 'waits'; // of a session without a task: at rest, or until other work is over

const LOOKS: Record<TaskStatus | SessionStatus, Look> = {
  done: { shape: 'disc', color: 'var(--ok)', text: 'var(--ok)', label: 'status.done' },
  running: { shape: 'pulse', color: 'var(--run)', text: 'var(--run)', label: 'status.running' },
  verifying: { shape: 'pulse', color: 'var(--run)', text: 'var(--run)', label: 'status.verifying' },
  waiting: { shape: 'square', color: 'var(--accent)', text: 'var(--accent)', label: 'status.waiting' },
  review: { shape: 'square', color: 'var(--review)', text: 'var(--review)', label: 'status.review' },
  failed: { shape: 'square', color: 'var(--fail)', text: 'var(--fail)', label: 'status.failed' },
  ready: { shape: 'ring', color: 'var(--text)', text: 'var(--text)', label: 'status.ready' },
  queued: { shape: 'ring', color: 'var(--dim)', text: 'var(--dim)', label: 'status.queued' },
  blocked: { shape: 'ring', color: 'var(--rail)', text: 'var(--dim)', label: 'status.blocked' },
  idle: { shape: 'ring', color: 'var(--dim)', text: 'var(--dim)', label: 'status.idle' },
  waits: { shape: 'ring', color: 'var(--text)', text: 'var(--text)', label: 'status.waits' },
};

export type StatusLike = Pick<TaskView, 'statusReason' | 'stale'> & {
  status: TaskStatus | SessionStatus;
  lastEvent?: Partial<TaskEvent> & { at: string } };

export function look(task: StatusLike): Look {
  const base = LOOKS[task.status];
  if (task.status === 'waiting' && task.statusReason?.startsWith('permission')) {
    return { ...base, label: 'status.permission' };
  }
  if (task.status === 'ready' && task.statusReason === 'launching') {
    return { ...LOOKS.running, label: 'status.launching' };
  }
  if (task.stale) return { ...base, color: 'var(--dim)' };
  return base;
}

export function statusLabel(task: StatusLike, now: Date): string {
  const label = t(look(task).label);
  if (!task.stale || !task.lastEvent) return label;
  return t('status.stale', { status: label, duration: duration(task.lastEvent.at, now) });
}

export function agentLabel(agent: AgentName): string {
  return t(`agent.${agent}`);
}
