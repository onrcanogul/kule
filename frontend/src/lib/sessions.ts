import { searchable, t, type TextKey } from '../i18n';
import type { PlanSnapshot, Relay, UnmatchedSession } from '../types/snapshot';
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

// proposals are the manager's messages that wait for the user's approval.
export function proposals(snapshot: PlanSnapshot): Relay[] {
  return snapshot.manager?.relays.filter((r) => r.kind === 'message' && r.status === 'proposed') ?? [];
}

// managerWaits counts what the manager needs the user for: messages to approve
// and a question to carry to its chat.
export function managerWaits(snapshot: PlanSnapshot): number {
  return proposals(snapshot).length + (toCarry(snapshot) ? 1 : 0);
}

export function toCarry({ manager }: PlanSnapshot): boolean {
  return !!manager?.web && manager.unasked > 0;
}

// needsUser tells the sessions that cannot go on without the user.
export function needsUser(x: UnmatchedSession): boolean {
  return x.status === 'waiting' || (x.current && x.outcome?.kind === 'asks');
}

// sessionTally sums current sessions up, leaving out what there is none of.
export function sessionTally(current: UnmatchedSession[]): string {
  const n = (fn: (x: UnmatchedSession) => boolean) => current.filter(fn).length;
  const parts: [TextKey, number][] = [
    ['session.tally.running', n((x) => x.status === 'running')],
    ['session.tally.waits', n((x) => x.outcome?.kind === 'waits')],
    ['session.tally.done', n((x) => x.outcome?.kind === 'done')],
  ];
  return parts.filter(([, count]) => count > 0).map(([key, count]) => t(key, { n: count })).join(' · ');
}

export function sessionMatches(x: UnmatchedSession, query: string): boolean {
  const q = searchable(query.trim());
  return !q || [sessionName(x), agentLabel(x.agent)].some((field) => searchable(field).includes(q));
}

export const sessionKey = (id: number) => `session-${id}`;
