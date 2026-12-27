import { t } from '../i18n/tr';
import { attentionSentence, findTask } from '../lib/tasks';
import { duration } from '../lib/time';
import type { Store, UiState } from '../store';
import type { PlanSnapshot, TaskView } from '../types/snapshot';
import { ActionButton } from './ActionButton';
import { Marker, Pane } from './primitives';

const COUNTDOWN_SECONDS = 10;

export function AttentionPane({ snapshot, store, ui, now }: { snapshot: PlanSnapshot; store: Store; ui: UiState; now: Date }) {
  const tasks = snapshot.attention.map((key) => findTask(snapshot, key)).filter((x) => x !== undefined);
  const { plan } = snapshot;
  return (
    <Pane title={<><span className="accent">{t('attention.title')}</span> {tasks.length > 0 && tasks.length}</>}>
      {tasks.map((task) => <AttentionRow key={task.key} task={task} store={store} ui={ui} now={now} />)}
      {tasks.length === 0 && (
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
          <span className="line dim">{attentionSentence(task)}</span>
        </span>
      </button>
      {left <= COUNTDOWN_SECONDS && <span className="dim">{t('attention.expires', { n: Math.max(0, left) })}</span>}
      <ActionButton task={task} action={attention.primary} store={store} ui={ui} variant="primary" />
      <ActionButton task={task} action={attention.secondary} store={store} ui={ui} variant="outline" />
    </div>
  );
}
