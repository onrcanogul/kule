import { useState } from 'react';
import { t } from '../i18n/tr';
import { needsUser, sessionKey, sessionLook, sessionMatches, sessionName, sessionTally } from '../lib/sessions';
import { duration } from '../lib/time';
import type { Store, UiState } from '../store';
import type { UnmatchedSession } from '../types/snapshot';
import { Button, Marker, Pane, Segments, StatusText } from './primitives';

interface Props { sessions: UnmatchedSession[]; store: Store; ui: UiState; now: Date }

// CurrentSessions lists the work the user runs in their own sessions, one row
// per session. kule follows it but does not direct it. The ones that need the
// user are in the attention pane and not repeated here.
export function CurrentSessions(props: Props) {
  const current = props.sessions.filter((x) => x.current && !needsUser(x));
  if (props.sessions.length === 0) return null;
  return (
    <Pane title={t('session.current')} side={sessionTally(current)}>
      {current.length === 0 && <p className="pane-note">{t(props.sessions.some(needsUser) ? 'session.allAsk' : 'session.noCurrent')}</p>}
      {current.map((x) => <SessionRow key={x.id} session={x} {...props} />)}
    </Pane>
  );
}

// OldSessions stays closed until it is asked for or a search looks inside.
export function OldSessions(props: Props) {
  const [open, setOpen] = useState(false);
  const old = props.sessions.filter((x) => !x.current);
  if (old.length === 0) return null;
  const found = props.ui.query.trim() ? old.filter((x) => sessionMatches(x, props.ui.query)) : [];
  const shown = open ? old : old.filter((x) => found.includes(x) || x.id === props.ui.session);
  return (
    <Pane title={<span className="dim">{t('session.old')} {old.length}</span>}>
      {shown.map((x) => <SessionRow key={x.id} session={x} {...props} />)}
      <Button variant="quiet" aria-expanded={open} onClick={() => setOpen(!open)}>{open ? t('session.hideOld') : t('session.showOld')}</Button>
    </Pane>
  );
}

function SessionRow({ session: x, store, ui, now }: { session: UnmatchedSession } & Props) {
  const selected = ui.session === x.id;
  const underway = x.status === 'running' || x.stepsDone < x.stepsTotal; // a full bar says nothing new
  const doing = x.status === 'running' && x.step ? x.step : (x.outcome?.text ?? x.lastMessage);
  return (
    <button
      type="button"
      className="session"
      data-card={sessionKey(x.id)}
      data-select={sessionKey(x.id)}
      data-selected={selected}
      data-faded={!sessionMatches(x, ui.query)}
      aria-pressed={selected}
      onClick={() => store.selectSession(x.id)}
    >
      <Marker task={sessionLook(x)} />
      <span className="cut session-name" title={sessionName(x)}>{sessionName(x)}</span>
      <StatusText task={sessionLook(x)} now={now} />
      <span className="dim session-time">{duration(x.lastEventAt, now)}</span>
      {(doing || (underway && x.stepsTotal > 0)) && (
        <span className="session-line dim">
          {underway && x.stepsTotal > 0 && <span className="session-steps"><Segments done={Array.from({ length: x.stepsTotal }, (_, i) => i < x.stepsDone)} />{t('session.progress', { done: x.stepsDone, n: x.stepsTotal })}</span>}
          <span className="cut">{doing}</span>
        </span>
      )}
      {x.note && <span className="session-line accent"><span className="cut">{t('session.noteLine', { note: x.note })}</span></span>}
    </button>
  );
}
