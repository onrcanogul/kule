import { act, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import type { Backend } from '../backend';
import { createFakeBackend } from '../backend.fake';
import { MainWindow } from '../screens/MainWindow';
import { samples } from '../screens/samples';
import { createStore } from '../store';
import type { PlanSnapshot } from '../types/snapshot';

async function open(snapshot: PlanSnapshot, patch: Partial<Backend> = {}) {
  const store = createStore({ ...createFakeBackend(snapshot, () => {}), ...patch });
  render(<MainWindow store={store} fixedNow={new Date(snapshot.generatedAt)} />);
  await act(async () => { store.connect(); });
  act(() => store.setView('sessions'));
  return { user: userEvent.setup() };
}

test('decisions that no longer hold stay in the log', async () => {
  const takeBackDecision = vi.fn(async () => {});
  const addDecision = vi.fn(async () => {});
  const copy = vi.fn(async () => {});
  const { user } = await open(samples.manager, { takeBackDecision, addDecision, copy });
  const pane = within(screen.getByRole('region', { name: 'decisions' }));
  expect(pane.getByText('2 hold')).toBeTruthy();
  expect(pane.queryByText('The invoices come before the stock report.')).toBeNull();
  await user.click(pane.getByRole('button', { name: 'show everything' }));
  const old = within(pane.getByRole('list', { name: 'changed or taken back' }));
  expect(old.getByText(/changed by d3/)).toBeTruthy();
  expect(old.getAllByRole('button')).toHaveLength(1); // one that was changed cannot come back
  await user.click(old.getByRole('button', { name: 'holds again d4' }));
  expect(takeBackDecision).toHaveBeenLastCalledWith(4, false);
  await user.click(pane.getByRole('button', { name: 'no longer holds d2' }));
  expect(takeBackDecision).toHaveBeenLastCalledWith(2, true);
  await user.click(pane.getByRole('button', { name: 'write down a decision' }));
  await user.type(pane.getByLabelText('write down a decision'), ' menu first ');
  await user.click(pane.getByRole('button', { name: 'add' }));
  expect(addDecision).toHaveBeenLastCalledWith('menu first');
  await user.click(pane.getByRole('button', { name: 'copy the log' }));
  expect(copy).toHaveBeenLastCalledWith('# decisions');
});

test('a work sheet is found, made, opened and disconnected', async () => {
  const useWorkSheet = vi.fn(async () => {});
  const { user } = await open({ ...samples.manager, workSheet: { own: false, open: 0, total: 0, found: ['plan.xlsx'] } }, { useWorkSheet });
  await user.click(screen.getByRole('button', { name: 'use plan.xlsx' }));
  expect(useWorkSheet).toHaveBeenLastCalledWith('plan.xlsx');
  await user.click(screen.getByRole('button', { name: 'make a new one' }));
  expect(useWorkSheet).toHaveBeenLastCalledWith('');
});

test('the pane says who keeps the file and what is wrong with it', async () => {
  const openWorkSheet = vi.fn(async () => {});
  const sheet = { ...samples.manager.workSheet, own: false, error: 'the file is gone' };
  const { user } = await open({ ...samples.manager, manager: undefined, workSheet: sheet }, { openWorkSheet });
  const pane = within(screen.getByRole('region', { name: 'work sheet' }));
  expect(pane.getByText(/9 open · 22 closed/)).toBeTruthy();
  expect(pane.getByText(/kule only reads it/).textContent).toContain('this needs a manager');
  expect(pane.getByRole('alert').textContent).toBe('the file is gone');
  await user.click(pane.getByRole('button', { name: 'open in excel' }));
  expect(openWorkSheet).toHaveBeenCalled();
});
