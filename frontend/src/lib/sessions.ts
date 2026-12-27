import { t } from '../i18n/tr';
import type { PlanSnapshot, UnmatchedSession } from '../types/snapshot';
import { agentLabel } from './status';

export function findSession(snapshot: PlanSnapshot | undefined, id: number | undefined): UnmatchedSession | undefined {
  return snapshot?.unmatchedSessions.find((x) => x.id === id);
}

export function sessionName(x: UnmatchedSession): string {
  return x.title || t('session.untitled', { agent: agentLabel(x.agent), folder: x.cwd.split('/').pop() || x.cwd });
}

// sessionLook lets a session use the same marker and label as a task.
export function sessionLook(x: UnmatchedSession) {
  return { status: x.status, statusReason: x.statusReason, stale: x.stale, lastEvent: { at: x.lastEventAt } };
}

export function sessionMatches(x: UnmatchedSession, query: string): boolean {
  const q = query.trim().toLocaleLowerCase('tr');
  return !q || [sessionName(x), agentLabel(x.agent)].some((field) => field.toLocaleLowerCase('tr').includes(q));
}

export const sessionKey = (id: number) => `session-${id}`;
