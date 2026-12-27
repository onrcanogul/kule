import { t } from '../i18n/tr';
import type { Store, UiState } from '../store';
import type { ActionId, TaskView } from '../types/snapshot';
import { Button, type ButtonVariant } from './primitives';

// ActionButton sends one task action and shows progress while it runs.
export function ActionButton({ task, action, store, ui, variant, block, hint }: {
  task: TaskView;
  action: ActionId;
  store: Store;
  ui: UiState;
  variant?: ButtonVariant;
  block?: boolean;
  hint?: string;
}) {
  const busy = ui.busy[task.key];
  return (
    <Button variant={variant} block={block} hint={hint} disabled={!!busy} onClick={() => store.act(task.key, action)}>
      {t(busy === action ? `busy.${action}` : `action.${action}`)}
    </Button>
  );
}
