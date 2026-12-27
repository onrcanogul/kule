import { act, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { App } from '../App';
import type { Backend } from '../backend';
import { createFakeBackend } from '../backend.fake';
import type { ActionId, PlanSnapshot } from '../types/snapshot';
import { base, samples } from './samples';

async function open(snapshot: PlanSnapshot = base) {
  window.location.hash = '#/menubar';
  let push: (s: PlanSnapshot) => void = () => {};
  let select: ((key: string, action?: ActionId) => void) | undefined;
  const fake = createFakeBackend(snapshot, () => {});
  const backend: Backend = {
    ...fake,
    act: vi.fn(async () => {}),
    showMain: vi.fn(async () => {}),
    setRunState: vi.fn(async () => {}),
    fitMenu: vi.fn(async () => {}),
    onSnapshot: (fn) => { push = fn; return fake.onSnapshot(fn); },
    onSelect: (fn) => { select = fn; return () => {}; },
  };
  await act(async () => { render(<App backend={backend} />); });
  return { backend, user: userEvent.setup(), push: (s: PlanSnapshot) => act(() => push(s)), selecting: () => !!select };
}

const actions = () => [...document.querySelectorAll('.menu-actions .btn')].map((x) => x.textContent);
const rows = () => [...document.querySelectorAll('.menu-task .strong')].map((x) => x.textContent);

test('shows the five parts, the longest waiting task open', async () => {
  const { selecting, backend } = await open();
  expect(rows()).toEqual([...base.attention, '3a']);
  expect(document.querySelectorAll('.menu-row[data-open="true"]')).toHaveLength(1);
  expect(actions()).toHaveLength(2);
  const text = document.body.textContent!;
  for (const want of ['kule / shop-api', 'plan running', 'your turn 3', 'asks for permission', 'your review', 'check failed', 'working 1', 'up next 1c 2c 3b', 'open window', 'pause plan']) {
    expect(text).toContain(want);
  }
  expect(selecting()).toBe(false); // selections are for the main window
  expect(backend.fitMenu).toHaveBeenCalled();
});

test('the open row shows what is asked before it can be allowed', async () => {
  const { backend, user } = await open({ ...base, attention: ['2b'] });
  expect(document.body.textContent).toContain('docker compose up -d postgres');
  await user.click(screen.getByText('allow'));
  expect(backend.act).toHaveBeenCalledWith('2b', 'allow', 1);
});

test('a row, a diff and the button open the main window', async () => {
  const { backend, user } = await open({ ...base, attention: ['1b'] });
  await user.click(screen.getByText('JWT login endpoint'));
  expect(backend.showMain).toHaveBeenLastCalledWith('1b');
  await user.click(screen.getByText("open diff"));
  expect(backend.showMain).toHaveBeenLastCalledWith('1b', 'openDiff');
  await user.click(screen.getByText('open window'));
  expect(backend.showMain).toHaveBeenLastCalledWith('');
  expect(backend.act).not.toHaveBeenCalled();
});

test('pauses the plan and follows new snapshots', async () => {
  const { backend, user, push } = await open();
  await user.click(screen.getByText('pause plan'));
  expect(backend.setRunState).toHaveBeenCalledWith('paused');
  push({ ...base, attention: [], plan: { ...base.plan, runState: 'paused' } });
  expect(screen.getByText('resume')).toBeTruthy();
  expect(document.body.textContent).toContain('nothing is waiting for you right now');
});

test.each(Object.keys(samples))('renders the "%s" sample', async (name) => {
  await open(samples[name]);
  expect(screen.getByText('open window')).toBeTruthy();
});
