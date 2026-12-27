import { expect, test } from 'vitest';
import sample from '../../../testdata/snapshot.json';
import { TASK_STATUSES, type PlanSnapshot } from './snapshot';

test('sample data matches the snapshot contract', () => {
  const snap = sample as PlanSnapshot;
  const tasks = snap.phases.flatMap((p) => p.tasks);
  expect(tasks).toHaveLength(snap.plan.totalCount);
  expect(snap.phases.map((p) => p.doneCount).reduce((a, b) => a + b)).toBe(snap.plan.doneCount);
  for (const task of tasks) {
    expect(TASK_STATUSES).toContain(task.status);
    expect(['claude', 'codex']).toContain(task.agent);
    expect(Array.isArray(task.needs)).toBe(true);
    if (task.status === 'blocked') expect(tasks.some((o) => o.key === task.waitingFor)).toBe(true);
    if (snap.attention.includes(task.key)) {
      expect(task.attention?.primary).toBeTruthy();
      expect(task.attention?.secondary).toBeTruthy();
    } else {
      expect(task.attention).toBeUndefined();
    }
  }
});
