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
  const backend: Backend = { ...createFakeBackend(snapshot, () => {}), ...patch };
  const store = createStore(backend);
  render(<MainWindow store={store} fixedNow={new Date(snapshot.generatedAt)} />);
  await act(async () => { store.connect(); });
  act(() => store.setView('sessions'));
  return { store, user: userEvent.setup() };
}
const without: PlanSnapshot = { ...samples.sessions, manager: undefined };

test('a message goes out only when the user says so', async () => {
  const answerRelay = vi.fn(async () => {});
  const { user } = await open(samples.manager, { answerRelay });
  const inbox = within(screen.getByLabelText('the manager wants to send'));
  expect(inbox.getByText('to invoice pdf layout')).toBeTruthy();
  expect(document.body.textContent).toContain('1 waiting for you');
  expect(document.body.textContent).not.toContain('nothing is waiting for you');
  await user.click(inbox.getByRole('button', { name: 'send' }));
  expect(answerRelay).toHaveBeenLastCalledWith(4, 'send');
  await user.click(inbox.getByRole('button', { name: 'do not send' }));
  expect(answerRelay).toHaveBeenLastCalledWith(4, 'drop');
});

test('a session that cannot be reached is opened with the message copied', async () => {
  const [answerRelay, copy, openSession] = [vi.fn(async () => {}), vi.fn(async () => {}), vi.fn(async () => {})];
  const { user } = await open(samples.manager, { answerRelay, copy, openSession });
  const rows = within(screen.getByLabelText('on their way')).getAllByRole('listitem');
  expect(rows[0].textContent).toContain('arrives when the session finishes its turn');
  expect(within(rows[0]).queryByRole('button', { name: /copy/ })).toBeNull();
  await user.click(within(rows[1]).getByRole('button', { name: 'copy and open the session' }));
  expect(copy).toHaveBeenLastCalledWith('Do the same for the audit log.');
  expect(answerRelay).toHaveBeenLastCalledWith(6, 'taken');
  expect(openSession).toHaveBeenLastCalledWith(3);
  await user.click(within(rows[2]).getByRole('button', { name: 'copy the message' })); // codex has no such link
  expect(copy).toHaveBeenLastCalledWith('Run it again with 200 users.');
  expect(openSession).toHaveBeenCalledTimes(1);
});

test('connects an existing conversation or a new one with a summary', async () => {
  const connectManager = vi.fn(async () => {});
  const { user } = await open(without, { connectManager });
  await user.click(screen.getByRole('button', { name: 'connect a manager' }));
  const connect = screen.getByRole('button', { name: 'connect' }) as HTMLButtonElement;
  expect(connect.disabled).toBe(true); // a new one has to be told something
  await user.click(await screen.findByRole('radio', { name: /shop roadmap/ }));
  await user.click(connect);
  expect(connectManager).toHaveBeenLastCalledWith('c1', 'shop roadmap', '');
  await user.click(screen.getByRole('radio', { name: 'start a new conversation' }));
  await user.type(screen.getByLabelText('what should it know'), 'a shop');
  await user.click(connect);
  expect(connectManager).toHaveBeenLastCalledWith('', '', 'a shop');
});

test('the connected manager can be written to, switched and disconnected', async () => {
  const calls = { tellManager: vi.fn(async () => {}), setManagerAuto: vi.fn(async () => {}), disconnectManager: vi.fn(async () => {}), installHooks: vi.fn(async () => ({ path: 'x', changed: true })) };
  const { user } = await open({ ...samples.manager, manager: { ...samples.manager.manager!, error: 'usage limit' } }, calls);
  const pane = within(screen.getByRole('region', { name: 'manager' }));
  expect(pane.getByRole('alert').textContent).toContain('usage limit');
  await user.click(pane.getByRole('button', { name: 'try again' }));
  expect(calls.tellManager).toHaveBeenLastCalledWith('');
  await user.type(pane.getByLabelText('write to the manager'), 'menu first');
  await user.click(pane.getByRole('button', { name: 'send' }));
  expect(calls.tellManager).toHaveBeenLastCalledWith('menu first');
  await user.click(pane.getByRole('switch'));
  expect(calls.setManagerAuto).toHaveBeenLastCalledWith(true);
  await user.click(pane.getByRole('button', { name: 'disconnect' }));
  expect(calls.disconnectManager).toHaveBeenCalled();
  await user.click(pane.getByRole('button', { name: 'connect again' }));
  expect(calls.installHooks).toHaveBeenLastCalledWith('claude');
});
