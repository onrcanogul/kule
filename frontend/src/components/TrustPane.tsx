import { t } from '../i18n/tr';
import { visible } from '../lib/text';
import type { Store } from '../store';
import { Button, Pane } from './primitives';

// TrustPane shows the plan's check commands until the user approves them.
export function TrustPane({ commands, store }: { commands: string[]; store: Store }) {
  return (
    <Pane title={<span className="accent">{t('trust.title')}</span>}>
      <div className="trust">
        <p>{t('trust.text')}</p>
        {commands.map((c) => <div className="command" key={c}><span className="dim">$ </span>{visible(c)}</div>)}
        <div className="trust-buttons">
          <Button variant="primary" onClick={() => store.run(store.backend.trustCommands(commands))}>{t('trust.approve')}</Button>
          <Button onClick={() => store.run(store.backend.editPlan())}>{t('problem.openFile')}</Button>
        </div>
      </div>
    </Pane>
  );
}
