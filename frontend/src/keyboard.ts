import { useEffect, type RefObject } from 'react';
import { sessionKey } from './lib/sessions';
import { viewOf, type Store, type UiState } from './store';

const CHORD_MS = 1000;

const selection = (s: UiState) => (s.session === undefined ? s.selected : sessionKey(s.session));

// useKeyboard wires the shortcut table in docs/06-interface.md.
export function useKeyboard(store: Store, search: RefObject<HTMLInputElement | null>) {
  useEffect(() => {
    let chordAt = -CHORD_MS;

    const onKey = (e: KeyboardEvent) => {
      const target = e.target instanceof HTMLElement ? e.target : document.body;
      if (e.metaKey || e.ctrlKey || e.altKey || e.isComposing) return;

      if (e.key === 'Escape') {
        const s = store.getState();
        if (target === search.current) {
          store.search('');
          target.blur();
        } else if (s.help) store.toggleHelp(false);
        else if (s.setup) store.toggleSetup(false);
        else if (s.confirm) store.cancelConfirm();
        else if (s.viewer) store.closeViewer();
        return;
      }
      if (target.closest('input, textarea, select, [contenteditable="true"]')) return;

      if (store.getState().setup || (store.getState().help && e.key !== '?')) return;

      // Enter and space belong to a focused control, except on elements that
      // only select the task that is already selected.
      if (e.key === 'Enter' || e.key === ' ') {
        const control = target.closest<HTMLElement>('button, a');
        if (control && control.dataset.select !== selection(store.getState())) return;
      }

      const chord = e.timeStamp - chordAt < CHORD_MS;
      chordAt = e.key === 'g' ? e.timeStamp : -CHORD_MS;
      const handlers: Record<string, () => unknown> = {
        j: () => store.move(1),
        k: () => store.move(-1),
        h: () => store.moveInRow(-1),
        l: () => store.moveInRow(1),
        t: () => store.actSelected('secondary'),
        Enter: () => store.actSelected('primary'),
        ' ': () => viewOf(store.getState()) === 'plan' && store.toggleRun(), // never a plan out of sight
        '/': () => search.current?.focus(),
        '?': () => store.toggleHelp(),
      };
      const handler = chord && e.key === 's' ? () => store.goToAttention() : handlers[e.key];
      if (!handler) return;
      e.preventDefault();
      if (e.repeat && (e.key === 'Enter' || e.key === 't' || e.key === ' ')) return;
      handler();
    };
    window.addEventListener('keydown', onKey);
    return () => window.removeEventListener('keydown', onKey);
  }, [store, search]);
}
