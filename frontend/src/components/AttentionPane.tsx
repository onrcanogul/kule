import { t } from '../i18n/tr';
import { needsUser, sessionKey, sessionLook, sessionName } from '../lib/sessions';
import { agentLabel } from '../lib/status';
import { findTask } from '../lib/tasks';
import { visible } from '../lib/text';
import { duration } from '../lib/time';
import { viewOf, type Store, type UiState } from '../store';
import type { PlanSnapshot, TaskView, UnmatchedSession } from '../types/snapshot';
import { ActionButton } from './ActionButton';
import { Button, Marker, Pane } from './primitives';
import { RequestText, Sentence } from './Sentence';

const COUNTDOWN_SECONDS = 10;

export function AttentionPane({ snapshot, store, ui, now }: { snapshot: PlanSnapshot; store: Store; ui: UiState; now: Date }) {
  const tasks = snapshot.attention.map((key) => findTask(snapshot, key)).filter((x) => x !== undefined);
  const asking = snapshot.unmatchedSessions.filter(needsUser);
  const count = tasks.length + asking.length;
  const { plan } = snapshot;
  return (
    <Pane title={<><span className="accent">{t('attention.title')}</span> {count > 0 && count}</>}>
      {tasks.map((task) => <AttentionRow key={task.key} task={task} store={store} ui={ui} now={now} />)}
      {asking.map((x) => <SessionAttention key={x.id} session={x} store={store} ui={ui} now={now} />)}
      {count === 0 && (
        <p className="pane-note">
          {viewOf(ui) === 'plan' && plan.finishedAt && plan.startedAt
            ? t('attention.planDone', { n: plan.totalCount, duration: duration(plan.startedAt, new Date(plan.finishedAt)) })
            : t('attention.empty')}
        </p>
      )}
    </Pane>
  );
}

function AttentionRow({ task, store, ui, now }: { task: TaskView; store: Store; ui: UiState; now: Date }) {
  const { attention } = task;
  if (!attention) return null;
  const left = attention.expiresAt ? secondsTo(attention.expiresAt, now) : Infinity;
  return (
    <div className="attention-row" data-selected={ui.selected === task.key} data-request={attention.permissionId}>
      <button type="button" className="attention-text" data-select={task.key} aria-pressed={ui.selected === task.key} onClick={() => store.select(task.key)}>
        <Marker task={task} />
        <span className="strong">{task.key}</span>
        <span className="wrap">
          <span className="line">{task.title}</span>
          <Sentence task={task} />
        </span>
      </button>
      {left <= COUNTDOWN_SECONDS && <span className="dim">{t('attention.expires', { n: Math.max(0, left) })}</span>}
      <ActionButton task={task} action={attention.primary} store={store} ui={ui} variant="primary" />
      <ActionButton task={task} action={attention.secondary} store={store} ui={ui} variant="outline" />
    </div>
  );
}

// SessionAttention is a question of a session outside the plan. A permission
// request is answered here; anything else leads to the session's own window. A
// question read from its last words can be put aside with the old sessions.
function SessionAttention({ session, store, ui, now }: { session: UnmatchedSession; store: Store; ui: UiState; now: Date }) {
  const selected = ui.session === session.id;
  const { request } = session;
  const asks = session.status === 'idle' ? session.outcome : undefined;
  const agent = agentLabel(session.agent);
  const busy = !!ui.busy[sessionKey(session.id)];
  const left = request ? secondsTo(request.expiresAt, now) : Infinity;
  return (
    <div className="attention-row" data-selected={selected} data-request={request?.id} data-card={sessionKey(session.id)}>
      <button type="button" className="attention-text" data-kind="session" data-select={sessionKey(session.id)} aria-pressed={selected} onClick={() => store.selectSession(session.id)}>
        <Marker task={sessionLook(session)} />
        <span className="wrap">
          <span className="line">{sessionName(session)}</span>
          {request ? <RequestText text={t('attention.permission', { agent, detail: visible(request.detail) })} />
            : <span className="line dim">{asks ? asks.text : t('attention.session', { agent })}</span>}
        </span>
      </button>
      {left <= COUNTDOWN_SECONDS && <span className="dim">{t('attention.expires', { n: Math.max(0, left) })}</span>}
      {request && <Button variant="primary" disabled={busy} onClick={() => void store.answerSession(session.id, true)}>{t('action.allow')}</Button>}
      {request && <Button variant="outline" disabled={busy} onClick={() => void store.answerSession(session.id, false)}>{t('action.deny')}</Button>}
      {session.agent === 'claude' && <Button variant={request ? 'quiet' : 'outline'} onClick={() => store.openSession(session.id)}>{t('session.open')}</Button>}
      {asks && <Button variant="quiet" onClick={() => void store.run(store.backend.shelveSession(session.id, false))}>{t('session.shelve')}</Button>}
    </div>
  );
}

const secondsTo = (at: string, now: Date) => Math.ceil((new Date(at).getTime() - now.getTime()) / 1000);
