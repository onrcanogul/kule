import { useEffect, useState } from 'react';
import { t } from '../i18n/tr';
import { sessionLook, sessionName } from '../lib/sessions';
import { agentLabel, look, statusLabel, type StatusLike } from '../lib/status';
import { visible } from '../lib/text';
import { clock } from '../lib/time';
import type { Store } from '../store';
import type { SessionDetail, SessionStep, UnmatchedSession } from '../types/snapshot';
import { Button, Field, Marker, Pane, StatusText } from './primitives';

const STEP: Record<SessionStep['status'], StatusLike> = {
  done: { status: 'done', stale: false },
  active: { status: 'running', stale: false },
  pending: { status: 'blocked', stale: false },
};

// SessionDetailPane shows what the agent recorded about a session.
export function SessionDetailPane({ session, store, now }: { session: UnmatchedSession; store: Store; now: Date }) {
  const [detail, setDetail] = useState<SessionDetail>();
  const { id, lastEventAt, status } = session;
  useEffect(() => {
    let current = true;
    void store.run(store.backend.getSessionDetail(id)).then((d) => { if (current && d) setDetail(d); });
    return () => { current = false; };
  }, [store, id, lastEventAt, status]);
  const steps = detail?.steps ?? [];
  const agent = agentLabel(session.agent);
  return (
    <Pane className="detail" aria-label={t('session.label')} title={<span className="dim">{t('session.pane', { agent })}</span>}>
      <div>
        <div className="detail-id">
          <span className="pill" style={{ color: look(sessionLook(session)).text }}><Marker task={sessionLook(session)} />{statusLabel(sessionLook(session), now)}</span>
        </div>
        <div className="detail-title">{sessionName(session)}</div>
      </div>
      <dl className="fields">
        <Field name={t('session.folder')}>{session.cwd}</Field>
        {detail?.branch && <Field name={t('detail.branch')}>{detail.branch}</Field>}
        <Field name={t('detail.lastEvent')}><span className="event-time">{clock(lastEventAt, now)}</span>{visible(detail?.activity ?? '')}</Field>
      </dl>
      {session.outcome && (
        <div className="block">
          <h3 className="dim">{t(`session.outcome.${session.outcome.kind}`)}</h3>
          <p className="message">{session.outcome.kind === 'done' ? (detail?.recap ?? session.outcome.text) : session.outcome.text}</p>
        </div>
      )}
      <Note session={session} store={store} />
      {steps.length > 0 && (
        <div className="block">
          <h3 className="dim">{t('session.steps', { done: steps.filter((x) => x.status === 'done').length, n: steps.length })}</h3>
          <ol className="steps">
            {steps.map((x, i) => (
              <li key={i}><Marker task={STEP[x.status]} /><span className="wrap">{x.text}</span><StatusText task={STEP[x.status]} now={now} /></li>
            ))}
          </ol>
        </div>
      )}
      {detail?.prompt && <Message title={t('session.prompt')} at={detail.promptAt} text={detail.prompt} now={now} />}
      {detail?.reply && <Message title={t('session.reply', { agent })} at={detail.replyAt} text={detail.reply} now={now} />}
      <div className="detail-actions">
        {session.agent === 'claude' && <Button variant="primary" block hint={t('key.enter')} onClick={() => store.openSession(id)}>{t('session.open')}</Button>}
        <div className="detail-extra">
          {session.status === 'idle' && (
            <Button variant="quiet" onClick={() => store.run(store.backend.shelveSession(id, !session.current))}>{t(session.current ? 'session.shelve' : 'session.unshelve')}</Button>
          )}
        </div>
      </div>
    </Pane>
  );
}

// Note keeps one line of the user's own, such as what the session waits for.
function Note({ session, store }: { session: UnmatchedSession; store: Store }) {
  const saved = session.note ?? '';
  const [text, setText] = useState(saved);
  useEffect(() => setText(saved), [saved]);
  const save = () => { if (text.trim() !== saved) void store.run(store.backend.noteSession(session.id, text.trim())); };
  return (
    <form className="block" onSubmit={(e) => { e.preventDefault(); save(); }}>
      <label className="dim" htmlFor="session-note">{t('session.note')}</label>
      <input id="session-note" className="note" type="text" maxLength={200} value={text} placeholder={t('session.notePlaceholder')} onChange={(e) => setText(e.target.value)} onBlur={save} />
    </form>
  );
}

function Message({ title, at, text, now }: { title: string; at?: string; text: string; now: Date }) {
  return (
    <div className="block">
      <h3 className="dim">{title}{at && ` · ${clock(at, now)}`}</h3>
      <p className="message">{text}</p>
    </div>
  );
}
