import { t } from '../i18n/tr';
import type { Store } from '../store';
import type { PlanSnapshot } from '../types/snapshot';
import { Button, Pane, ProgressBar, Stepper, Switch } from './primitives';
import { PlanState } from './TopBar';

export function PlanPane({ snapshot, store }: { snapshot: PlanSnapshot; store: Store }) {
  const { plan } = snapshot;
  const { backend, run } = store;
  const runLabel = { idle: 'plan.start', running: 'plan.pause', paused: 'plan.resume' } as const;
  return (
    <Pane title={<span className="dim">{t('plan.title')}</span>} level={1}>
      <div className="plan-row">
        <span className="strong">{plan.name}</span>
        <span className="plan-progress">
          <ProgressBar done={plan.doneCount} total={plan.totalCount} />
          <span className="dim">{t('plan.progress', { done: plan.doneCount, total: plan.totalCount })}</span>
        </span>
        <PlanState snapshot={snapshot} />
        <div className="plan-controls">
          <Stepper value={plan.maxParallel} min={1} max={8} onChange={(n) => run(backend.setMaxParallel(n))} />
          <Switch on={plan.autoAdvance} onChange={(on) => run(backend.setAutoAdvance(on))}>{t('plan.auto')}</Switch>
          <Switch on={snapshot.approvals.mode === 'all'} onChange={(on) => run(backend.setApproval(on ? 'all' : 'ask'))}>{t('plan.approveAll')}</Switch>
          {!plan.finishedAt && (
            <Button variant={plan.runState === 'idle' ? 'primary' : 'plain'} onClick={() => store.toggleRun()}>
              {t(runLabel[plan.runState])}
            </Button>
          )}
          <Button onClick={() => run(backend.editPlan())}>{t('plan.edit')}</Button>
        </div>
      </div>
      {plan.runState === 'paused' && <p className="pane-note">{t('plan.pausedNote')}</p>}
    </Pane>
  );
}
