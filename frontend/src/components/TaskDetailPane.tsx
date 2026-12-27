import type { ReactNode } from 'react';
import { t } from '../i18n/tr';
import { agentLabel, look, statusLabel } from '../lib/status';
import { actionsFor, eventText, phaseOf } from '../lib/tasks';
import { visible } from '../lib/text';
import { clock } from '../lib/time';
import type { Store, UiState } from '../store';
import type { PlanSnapshot, TaskView } from '../types/snapshot';
import { ActionButton } from './ActionButton';
import { Button, Marker, Pane } from './primitives';

export function TaskDetailPane({ snapshot, task, store, ui, now }: {
  snapshot: PlanSnapshot;
  task: TaskView;
  store: Store;
  ui: UiState;
  now: Date;
}) {
  const phase = phaseOf(snapshot, task.key);
  const actions = actionsFor(task);
  const { lastVerify: verify, lastEvent } = task;
  return (
    <Pane
      className="detail"
      aria-label={t('detail.label')}
      title={<span className="dim">{t('detail.phase', { key: phase?.key ?? '', name: phase?.name ?? '' })}</span>}
    >
      <div>
        <div className="detail-id">
          <span className="detail-key">{task.key}</span>
          <span className="pill" style={{ color: look(task).text }}><Marker task={task} />{statusLabel(task, now)}</span>
        </div>
        <div className="detail-title">{task.title}</div>
      </div>
      <dl className="fields">
        <Field name={t('detail.agent')}>{agentLabel(task.agent)}</Field>
        <Field name={t('detail.branch')}>{task.branch ?? t('detail.noBranch')}</Field>
        <Field name={t('detail.lastEvent')}>
          {lastEvent ? <><span className="event-time">{clock(lastEvent.at, now)}</span>{eventText(lastEvent)}</> : t('detail.noEvent')}
        </Field>
      </dl>
      {task.mergeHint && (
        <p className="accent">{t('detail.mergeHint', { base: task.needs[0], others: task.mergeHint.join(', ') })}</p>
      )}
      <div className="block">
        <h3 className="dim">{t('detail.verify')}</h3>
        {task.verifyCmd && <div className="command"><span className="dim">$ </span>{visible(task.verifyCmd)}</div>}
        <div className="dim">
          {!task.verifyCmd ? t('detail.noVerify')
            : !verify ? t('detail.verifyNever')
            : verify.passed ? t('detail.verifyPassed', { at: clock(verify.at, now) })
            : t('detail.verifyFailed', { summary: verify.summary, at: clock(verify.at, now) })}
        </div>
      </div>
      {task.lastMessage && (
        <div className="block">
          <h3 className="dim">{t('detail.message')}</h3>
          <p className="message">{task.lastMessage}</p>
        </div>
      )}
      <div className="detail-actions">
        {ui.confirm === task.key ? (
          <>
            <p role="alert">{t('detail.confirmStart', { key: task.waitingFor ?? '' })}</p>
            <Button variant="primary" block hint={t('key.enter')} onClick={() => store.act(task.key, 'startNow', true)}>{t('detail.confirmYes')}</Button>
            <Button block hint={t('key.escape')} onClick={store.cancelConfirm}>{t('detail.confirmNo')}</Button>
          </>
        ) : (
          <>
            <ActionButton task={task} action={actions.primary} store={store} ui={ui} variant="primary" block hint={t('key.enter')} />
            <ActionButton task={task} action={actions.secondary} store={store} ui={ui} block hint="t" />
            {actions.extra.length > 0 && (
              <div className="detail-extra">
                {actions.extra.map((a) => <ActionButton key={a} task={task} action={a} store={store} ui={ui} variant="quiet" />)}
              </div>
            )}
          </>
        )}
      </div>
    </Pane>
  );
}

function Field({ name, children }: { name: string; children: ReactNode }) {
  return <><dt className="dim">{name}</dt><dd>{children}</dd></>;
}
