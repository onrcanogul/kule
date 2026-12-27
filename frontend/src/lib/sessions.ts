import { t, type TextKey } from '../i18n/tr';
import type { PlanSnapshot, UnmatchedSession } from '../types/snapshot';
import { agentLabel, type StatusLike } from './status';

export function findSession(snapshot: PlanSnapshot | undefined, id: number | undefined): UnmatchedSession | undefined {
  return snapshot?.unmatchedSessions.find((x) => x.id === id);
}

export function sessionName(x: UnmatchedSession): string {
  return x.title || t('session.untitled', { agent: agentLabel(x.agent), folder: x.cwd.split('/').pop() || x.cwd });
}

const AT_REST = { asks: 'waiting', waits: 'waits', done: 'done' } as const;

// sessionLook lets a session use the same marker and label as a task.
export function sessionLook(x: UnmatchedSession): StatusLike {
  return { status: x.status === 'idle' && x.outcome ? AT_REST[x.outcome.kind] : x.status, statusReason: x.statusReason, stale: x.stale, lastEvent: { at: x.lastEventAt } };
}

// needsUser tells the sessions that cannot go on without the user.
export function needsUser(x: UnmatchedSession): boolean {
  return x.status === 'waiting' || (x.current && x.outcome?.kind === 'asks');
}

// sessionTally sums current sessions up, leaving out what there is none of.
export function sessionTally(current: UnmatchedSession[]): string {
  const n = (fn: (x: UnmatchedSession) => boolean) => current.filter(fn).length;
  const parts: [TextKey, number][] = [
    ['session.tally.asks', n(needsUser)],
    ['session.tally.running', n((x) => x.status === 'running')],
    ['session.tally.waits', n((x) => x.outcome?.kind === 'waits')],
    ['session.tally.done', n((x) => x.outcome?.kind === 'done')],
  ];
  return parts.filter(([, count]) => count > 0).map(([key, count]) => t(key, { n: count })).join(' · ');
}

export function sessionMatches(x: UnmatchedSession, query: string): boolean {
  const q = query.trim().toLocaleLowerCase('tr');
  return !q || [sessionName(x), agentLabel(x.agent)].some((field) => field.toLocaleLowerCase('tr').includes(q));
}

export const sessionKey = (id: number) => `session-${id}`;
