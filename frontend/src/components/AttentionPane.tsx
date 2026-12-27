import { t } from '../i18n/tr';
import { sessionKey, sessionLook, sessionName } from '../lib/sessions';
import { agentLabel } from '../lib/status';
import { findTask } from '../lib/tasks';
import { duration } from '../lib/time';
import type { Store, UiState } from '../store';
import type { PlanSnapshot, TaskView, UnmatchedSession } from '../types/snapshot';
import { ActionButton } from './ActionButton';
import { Button, Marker, Pane } from './primitives';
import { Sentence } from './Sentence';

const COUNTDOWN_SECONDS = 10;

export function AttentionPane({ snapshot, store, ui, now }: { snapshot: PlanSnapshot; store: Store; ui: UiState; now: Date }) {
  const tasks = snapshot.attention.map((key) => findTask(snapshot, key)).filter((x) => x !== undefined);
  const asking = snapshot.unmatchedSessions.filter((x) => x.status === 'waiting');
  const count = tasks.length + asking.length;
  const { plan } = snapshot;
  return (
    <Pane title={<><span className="accent">{t('attention.title')}</span> {count > 0 && count}</>}>
      {tasks.map((task) => <AttentionRow key={task.key} task={task} store={store} ui={ui} now={now} />)}
      {asking.map((x) => <SessionAttention key={x.id} session={x} store={store} ui={ui} />)}
      {count === 0 && (
        <p className="pane-note">
          {plan.finishedAt && plan.startedAt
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
  const left = attention.expiresAt ? Math.ceil((new Date(attention.expiresAt).getTime() - now.getTime()) / 1000) : Infinity;
  return (
    <div className="attention-row" data-selected={ui.selected === task.key}>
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

// kule cannot answer for a session it did not open; it leads to the question.
function SessionAttention({ session, store, ui }: { session: UnmatchedSession; store: Store; ui: UiState }) {
  const selected = ui.session === session.id;
  return (
    <div className="attention-row" data-selected={selected}>
      <button type="button" className="attention-text" data-kind="session" data-select={sessionKey(session.id)} aria-pressed={selected} onClick={() => store.selectSession(session.id)}>
        <Marker task={sessionLook(session)} />
        <span className="wrap">
          <span className="line">{sessionName(session)}</span>
          <span className="dim">{t('attention.session', { agent: agentLabel(session.agent) })}</span>
        </span>
      </button>
      {session.agent === 'claude' && <Button variant="primary" onClick={() => store.openSession(session.id)}>{t('session.open')}</Button>}
    </div>
  );
}
