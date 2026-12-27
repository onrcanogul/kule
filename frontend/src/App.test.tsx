import { act, render, screen } from '@testing-library/react';
import { expect, test } from 'vitest';
import { App } from './App';
import type { Backend } from './backend';
import { createFakeBackend } from './backend.fake';
import { base } from './screens/samples';
import type { PlanSnapshot } from './types/snapshot';

test('shows the first snapshot and every later one', async () => {
  let push: (s: PlanSnapshot) => void = () => {};
  const backend: Backend = { ...createFakeBackend(base, () => {}), onSnapshot: (fn) => { push = fn; return () => {}; } };
  render(<App backend={backend} />);
  expect(await screen.findByText('2/9 görev bitti')).toBeTruthy();
  act(() => push({ ...base, plan: { ...base.plan, doneCount: 3 } }));
  expect(screen.getByText('3/9 görev bitti')).toBeTruthy();
});
