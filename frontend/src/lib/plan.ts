import type { TextKey } from '../i18n/tr';
import type { PlanSnapshot } from '../types/snapshot';

const LOOKS = {
  idle: { color: 'var(--dim)', label: 'plan.idle' },
  running: { color: 'var(--run)', label: 'plan.running' },
  paused: { color: 'var(--accent)', label: 'plan.paused' },
} as const satisfies Record<string, { color: string; label: TextKey }>;

// planLook is the colour and word for the state of the whole plan.
export function planLook(plan: PlanSnapshot['plan']): { color: string; label: TextKey } {
  return plan.finishedAt ? { color: 'var(--ok)', label: 'plan.finished' } : LOOKS[plan.runState];
}
