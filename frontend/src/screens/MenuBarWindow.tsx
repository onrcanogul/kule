import { useLayoutEffect, useRef } from 'react';
import { ActionButton } from '../components/ActionButton';
import { Button, Dot, Marker, Pane } from '../components/primitives';
import { Sentence } from '../components/Sentence';
import { t } from '../i18n/tr';
import { planLook } from '../lib/plan';
import { needsUser, sessionLook, sessionName } from '../lib/sessions';
import { agentLabel, look, statusLabel } from '../lib/status';
import { allTasks, findTask, isRunning } from '../lib/tasks';
import { duration } from '../lib/time';
import { useNow, useStore, type Store, type UiState } from '../store';
import type { ActionId, TaskView } from '../types/snapshot';

const SHOWN_IN_MAIN: ActionId[] = ['openDiff', 'openLog'];

export function MenuBarWindow({ store, fixedNow }: { store: Store; fixedNow?: Date }) {
  const ui = useStore(store);
  const { snapshot } = ui;
  const now = useNow(snapshot, fixedNow);
  const root = useRef<HTMLDivElement>(null);
  const { backend } = store;
  useLayoutEffect(() => {
    if (root.current) void backend.fitMenu(Math.ceil(root.current.getBoundingClientRect().height));
  });

  if (!snapshot) return <main className="menu" aria-busy="true" />;
  const { plan, problem, project } = snapshot;
  const waiting = snapshot.attention.map((key) => findTask(snapshot, key)).filter((x) => x !== undefined);
  const asking = snapshot.unmatchedSessions.filter(needsUser);
  const count = waiting.length + asking.length;
  const running = allTasks(snapshot).filter(isRunning);
  const next = allTasks(snapshot).filter((x) => ['blocked', 'ready', 'queued'].includes(x.status) && !isRunning(x));
  const status = planLook(plan);
  const show = (key: string) => void store.run(backend.showMain(key));
  const canRun = plan.startedAt && plan.totalCount > 0 && !plan.finishedAt;
  const runLabel = plan.runState === 'running' ? 'menu.pause' : plan.runState === 'paused' ? 'menu.resume' : 'menu.start';
  return (
    <div className="menu" ref={root}>
      <header className="menu-top">
        <h1 className="cut"><span className="brand">{t('app.name')}</span> <span className="dim">/</span> {project.name}</h1>
        {plan.startedAt && <Dot color={status.color}>{t('menu.plan', { status: t(status.label) })}</Dot>}
      </header>
      {problem && !snapshot.unmatchedSessions.length ? (
        <Pane title={t(`problem.${problem.kind}.title`)}>
          <p className="pane-note">{t(`problem.${problem.kind}.text`, { path: project.path })}</p>
        </Pane>
      ) : (
        <Pane title={<><span className="accent">{t('attention.title')}</span> {count > 0 && count}</>}>
          {waiting.map((task, i) => (
            <MenuRow key={task.key} task={task} now={now} onOpen={show} open={i === 0} sub={<WaitingText task={task} />}>
              {i === 0 && <MenuActions task={task} store={store} ui={ui} />}
            </MenuRow>
          ))}
          {asking.map((x) => (
            <div className="menu-row" key={x.id}>
              <button type="button" className="menu-task" data-kind="session" onClick={() => void store.run(backend.showSession(x.id))}>
                <Marker task={sessionLook(x)} />
                <span className="cut"><span className="line cut">{sessionName(x)}</span><span className="line" style={{ color: look(sessionLook(x)).text }}>{x.status === 'waiting' ? t('menu.permission') : t(look(sessionLook(x)).label)}</span></span>
                <span className="dim">{duration(x.lastEventAt, now)}</span>
              </button>
            </div>
          ))}
          {count === 0 && <p className="pane-note">{t('attention.empty')}</p>}
        </Pane>
      )}
      {running.length > 0 && (
        <Pane title={<><span className="dim">{t('menu.running')}</span> {running.length}</>}>
          {running.map((task) => (
            <MenuRow key={task.key} task={task} now={now} onOpen={show} sub={
              <span className="line dim">{task.stale || task.status !== 'running' ? statusLabel(task, now) : agentLabel(task.agent)}</span>
            } />
          ))}
        </Pane>
      )}
      {plan.startedAt && next.length > 0 && <p className="menu-next dim">{t('menu.next')} <span className="bright">{next.map((x) => x.key).join(' ')}</span></p>}
      {ui.error && <p className="menu-next fail" role="alert">{ui.error}</p>}
      <div className="menu-buttons">
        <Button variant="primary" onClick={() => show('')}>{t('menu.open')}</Button>
        {canRun && <Button onClick={() => void store.toggleRun()}>{t(runLabel)}</Button>}
      </div>
    </div>
  );
}

function WaitingText({ task }: { task: TaskView }) {
  const asks = task.statusReason === 'permission';
  return <span className="line" style={{ color: look(task).text }}>{asks ? t('menu.permission') : t(look(task).label)}</span>;
}

function MenuRow({ task, now, sub, open = false, onOpen, children }: {
  task: TaskView;
  now: Date;
  sub: React.ReactNode;
  open?: boolean;
  onOpen: (key: string) => void;
  children?: React.ReactNode;
}) {
  return (
    <div className="menu-row" data-open={open}>
      <button type="button" className="menu-task" onClick={() => onOpen(task.key)}>
        <Marker task={task} />
        <span className="strong">{task.key}</span>
        <span className="cut"><span className="line cut">{task.title}</span>{sub}</span>
        <span className="dim">{task.since && duration(task.since, now)}</span>
      </button>
      {children}
    </div>
  );
}

// MenuActions uses the same store actions as the main window. A diff or a log
// needs room, so those open the main window instead.
function MenuActions({ task, store, ui }: { task: TaskView; store: Store; ui: UiState }) {
  const { attention } = task;
  if (!attention) return null;
  const button = (action: ActionId, variant: 'primary' | 'outline') =>
    SHOWN_IN_MAIN.includes(action)
      ? <Button variant={variant} onClick={() => void store.run(store.backend.showMain(task.key, action))}>{t(`action.${action}`)}</Button>
      : <ActionButton task={task} action={action} store={store} ui={ui} variant={variant} />;
  return (
    <>
      {attention.kind === 'permission' && <div className="menu-detail"><Sentence task={task} /></div>}
      <div className="menu-actions">
        {button(attention.primary, 'primary')}
        {button(attention.secondary, 'outline')}
      </div>
    </>
  );
}
