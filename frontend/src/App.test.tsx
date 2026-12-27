import { render, screen } from '@testing-library/react';
import { expect, test } from 'vitest';
import { App } from './App';

test('shows the app name', async () => {
  render(<App />);
  expect(await screen.findByText('kule')).toBeTruthy();
});
