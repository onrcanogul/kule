import { useState } from 'react';
import { t } from '../i18n/tr';
import { sessionKey, sessionLook, sessionMatches, sessionName } from '../lib/sessions';
import { agentLabel } from '../lib/status';
import { duration } from '../lib/time';
import type { Store, UiState } from '../store';
import type { UnmatchedSession } from '../types/snapshot';
import { Button, Marker, StatusText } from './primitives';

const FEW = 6;

// SessionRow shows the sessions the user opened outside kule, below the phases.
export function SessionRow({ sessions, store, ui, now }: { sessions: UnmatchedSession[]; store: Store; ui: UiState; now: Date }) {
  const [all, setAll] = useState(false);
  const open = all || ui.query.trim() !== ''; // a search looks at every session
  const shown = open ? sessions : sessions.filter((x, i) => i < FEW || x.id === ui.session);
  return (
    <section className="session-row" aria-label={t('session.row')}>
      <div className="phase">
        <h3 className="phase-name">{t('session.row')}</h3>
        <div className="dim">{t('session.count', { running: sessions.filter((x) => x.status === 'running').length, n: sessions.length })}</div>
      </div>
      <div className="session-cards">
        {shown.map((x) => (
          <button
            type="button"
            className="card"
            key={x.id}
            data-card={sessionKey(x.id)}
            data-select={sessionKey(x.id)}
            data-selected={ui.session === x.id}
            data-pending={x.status === 'idle'}
            data-faded={!sessionMatches(x, ui.query)}
            aria-pressed={ui.session === x.id}
            title={sessionName(x)}
            onClick={() => store.selectSession(x.id)}
          >
            <span className="card-head"><Marker task={sessionLook(x)} /><StatusText task={sessionLook(x)} now={now} className="cut" /></span>
            <span className="cut">{sessionName(x)}</span>
            <span className="cut dim">{t('card.meta', { agent: agentLabel(x.agent), when: duration(x.lastEventAt, now) })}</span>
          </button>
        ))}
        {sessions.length > FEW && !ui.query.trim() && (
          <Button variant="quiet" aria-expanded={all} onClick={() => setAll(!all)}>{all ? t('session.fewer') : t('session.all', { n: sessions.length })}</Button>
        )}
      </div>
    </section>
  );
}
