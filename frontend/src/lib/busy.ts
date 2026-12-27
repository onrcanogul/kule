import { useState } from 'react';
import type { Store } from '../store';

// useBusy runs one thing at a time and shows its error in the status bar.
export function useBusy(store: Store): [boolean, (work: Promise<unknown>) => Promise<void>] {
  const [busy, setBusy] = useState(false);
  return [busy, async (work) => {
    setBusy(true);
    await store.run(work);
    setBusy(false);
  }];
}
