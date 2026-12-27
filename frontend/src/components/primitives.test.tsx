import { readFileSync, readdirSync } from 'node:fs';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { expect, test, vi } from 'vitest';
import { look, statusLabel, type StatusLike } from '../lib/status';
import { Button, Marker, Stepper, Switch } from './primitives';

const now = new Date('2026-12-27T11:04:00Z');
const s = (status: StatusLike['status'], statusReason?: string): StatusLike => ({ status, statusReason, stale: false });

test.each([
  [s('done'), 'disc', '--ok', 'bitti'],
  [s('running'), 'pulse', '--run', 'çalışıyor'],
  [s('verifying'), 'pulse', '--run', 'kontrol ediliyor'],
  [s('waiting', 'permission'), 'square', '--accent', 'izin bekliyor'],
  [s('waiting', 'turn_ended'), 'square', '--accent', 'cevap bekliyor'],
  [s('waiting', 'session_closed'), 'square', '--accent', 'cevap bekliyor'],
  [s('review'), 'square', '--review', 'kontrol sende'],
  [s('failed'), 'square', '--fail', 'kontrol kaldı'],
  [s('ready'), 'ring', '--text', 'hazır'],
  [s('queued'), 'ring', '--dim', 'yuva bekliyor'],
  [s('blocked'), 'ring', '--rail', 'sırada'],
] as const)('%o draws %s in %s', (task, shape, color, label) => {
  const { container } = render(<Marker task={task} />);
  const mark = container.querySelector<HTMLElement>('.marker')!;
  expect(mark.dataset.shape).toBe(shape);
  expect(mark.style.getPropertyValue('--mark')).toBe(`var(${color})`);
  expect(statusLabel(task, now)).toBe(label);
});

test('a silent task is dimmed and says for how long', () => {
  const task: StatusLike = { status: 'running', stale: true, lastEvent: { at: '2026-12-27T10:52:00Z', kind: 'tool_used', summary: '' } };
  expect(look(task).color).toBe('var(--dim)');
  expect(statusLabel(task, now)).toBe('çalışıyor · 12 dk sessiz');
});

test('controls are reachable and operable by keyboard', async () => {
  const click = vi.fn(), toggle = vi.fn(), step = vi.fn();
  render(<><Button onClick={click}>a</Button><Switch on={false} onChange={toggle}>b</Switch><Stepper value={8} min={1} max={8} onChange={step} /></>);
  const user = userEvent.setup();
  await user.tab();
  await user.keyboard('{Enter}');
  await user.tab();
  await user.keyboard(' ');
  await user.tab();
  await user.keyboard('{Enter}');
  expect(click).toHaveBeenCalledOnce();
  expect(toggle).toHaveBeenCalledWith(true);
  expect(step).toHaveBeenCalledWith(7);
  expect(screen.getByLabelText('paralel agent sayısını artır')).toHaveProperty('disabled', true);
});

test('colours come from tokens and motion can be reduced', () => {
  const styles = 'src/styles/';
  for (const file of readdirSync(styles).filter((f) => f !== 'tokens.css')) {
    expect(readFileSync(styles + file, 'utf8'), file).not.toMatch(/#[0-9a-f]{3,8}\b|rgba?\(/i);
  }
  for (const dir of ['src/components/', 'src/screens/']) {
    for (const file of readdirSync(dir).filter((f) => !f.includes('.test.'))) {
      expect(readFileSync(dir + file, 'utf8'), file).not.toMatch(/#[0-9a-f]{6}\b|rgba?\(/i);
    }
  }
  expect(readFileSync(styles + 'base.css', 'utf8')).toMatch(/prefers-reduced-motion: reduce\) \{\s*\.marker\[data-shape='pulse'\] \{ animation: none/);
});
