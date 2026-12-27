import { useState } from 'react';
import { t } from '../i18n/tr';
import { allTasks } from '../lib/tasks';
import type { Store } from '../store';
import type { PlanSnapshot } from '../types/snapshot';
import { Button, Pane } from './primitives';

// ProgressPane asks whether finished tasks belong to the plan as it reads now.
export function ProgressPane({ snapshot, store }: { snapshot: PlanSnapshot; store: Store }) {
  const [busy, setBusy] = useState<'keep' | 'reset'>();
  const done = allTasks(snapshot).filter((x) => x.status === 'done').map((x) => x.key);
  const choose = async (choice: 'keep' | 'reset') => {
    setBusy(choice);
    await store.run(store.backend.progress(choice));
    setBusy(undefined);
  };
  return (
    <Pane title={<span className="accent">{t('progress.title')}</span>}>
      <div className="trust">
        <p>{done.length > 0 ? t('progress.text', { keys: done.join(', ') }) : t('progress.none')}</p>
        <div className="trust-buttons">
          <Button variant="primary" disabled={!!busy} onClick={() => choose('keep')}>{t('progress.keep')}</Button>
          <Button disabled={!!busy} onClick={() => choose('reset')}>{t(busy === 'reset' ? 'progress.resetting' : 'progress.reset')}</Button>
        </div>
      </div>
    </Pane>
  );
}
