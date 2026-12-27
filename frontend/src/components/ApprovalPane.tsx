import { useState } from 'react';
import { t } from '../i18n/tr';
import { agentLabel } from '../lib/status';
import { clock } from '../lib/time';
import type { Store } from '../store';
import type { ApprovalMode, PlanSnapshot } from '../types/snapshot';
import { Button, Pane } from './primitives';

const MODES: ApprovalMode[] = ['ask', 'safe', 'all'];

// ApprovalPane sets what runs in this project without asking and lists how the
// last requests ended, those nobody was asked about included.
export function ApprovalPane({ snapshot, store, now }: { snapshot: PlanSnapshot; store: Store; now: Date }) {
  const { mode, recent } = snapshot.approvals;
  const [open, setOpen] = useState(false);
  return (
    <Pane title={<span className="dim">{t('approval.title')}</span>}>
      <div role="radiogroup" aria-label={t('approval.label')}>
        {MODES.map((m) => (
          <button key={m} type="button" role="radio" aria-checked={m === mode} className="choice" onClick={() => m !== mode && void store.run(store.backend.setApproval(m))}>
            <span className="choice-mark" aria-hidden="true" />
            <span className="choice-name">{t(`approval.${m}`)}</span>
          </button>
        ))}
      </div>
      <p className="pane-note">{t(`approval.${mode}.note`)}</p>
      {recent.length > 0 && <Button variant="quiet" aria-expanded={open} onClick={() => setOpen(!open)}>{t(open ? 'approval.hideRecent' : 'approval.showRecent')}</Button>}
      {open && recent.length > 0 && (
        <ul className="answered" aria-label={t('approval.recent')}>
          {recent.map((a) => (
            <li key={a.id}>
              <span className="cut" title={a.detail}>{a.detail}</span>
              <span className="dim cut">{t(`approval.was.${a.decision}`)} · {clock(a.at, now)} · {a.taskKey || a.session || agentLabel(a.agent)}</span>
            </li>
          ))}
        </ul>
      )}
    </Pane>
  );
}
