import type { CSSProperties } from 'react';
import { t } from '../i18n/tr';
import { cardMeta, matches } from '../lib/tasks';
import type { Store, UiState } from '../store';
import type { PhaseView, PlanSnapshot, TaskView } from '../types/snapshot';
import { Marker, Pane, Segments, StatusText } from './primitives';
import { SessionRow } from './SessionRow';

const MIN_COLUMNS = 3;

export function BoardPane({ snapshot, store, ui, now }: { snapshot: PlanSnapshot; store: Store; ui: UiState; now: Date }) {
  const { plan, phases } = snapshot;
  const columns = Math.max(MIN_COLUMNS, ...phases.map((p) => p.tasks.length));
  const [before, after] = t('board.active').split('{ratio}');
  return (
    <Pane
      title={t('board.title')}
      side={<>{before}<span className="bright">{plan.activeSessions}/{plan.maxParallel}</span>{after}</>}
    >
      <div className="board-scroll">
        <div className="board" data-wide={columns > MIN_COLUMNS} style={{ '--columns': columns } as CSSProperties}>
          <div className="board-line board-steps dim">
            <span />
            {Array.from({ length: columns }, (_, i) => <span key={i}>{t('board.step', { n: i + 1 })}</span>)}
          </div>
          {phases.map((phase) => <PhaseRow key={phase.key} phase={phase} store={store} ui={ui} now={now} />)}
        </div>
      </div>
      <p className="pane-note">{t('board.note')}</p>
      {snapshot.unmatchedSessions.length > 0 && <SessionRow sessions={snapshot.unmatchedSessions} store={store} ui={ui} now={now} />}
    </Pane>
  );
}

function PhaseRow({ phase, store, ui, now }: { phase: PhaseView; store: Store; ui: UiState; now: Date }) {
  return (
    <div className="board-line">
      <div className="phase">
        <div className="phase-name">{phase.name}</div>
        <div className="phase-progress dim">
          <Segments done={phase.tasks.map((x) => x.status === 'done')} />
          <span>{phase.doneCount}/{phase.tasks.length}</span>
        </div>
      </div>
      {phase.tasks.map((task, i) => (
        <div className="cell" key={task.key}>
          <span className="stub" data-kind={i === 0 ? 'none' : phase.tasks[i - 1].status === 'done' ? 'solid' : 'dashed'} aria-hidden="true" />
          <TaskCard task={task} selected={ui.selected === task.key} faded={!matches(task, ui.query)} now={now} onSelect={() => store.select(task.key)} />
        </div>
      ))}
    </div>
  );
}

function TaskCard({ task, selected, faded, now, onSelect }: {
  task: TaskView;
  selected: boolean;
  faded: boolean;
  now: Date;
  onSelect: () => void;
}) {
  const pending = task.status === 'blocked' || task.status === 'ready' || task.status === 'queued';
  return (
    <button
      type="button"
      className="card"
      data-card={task.key}
      data-select={task.key}
      data-selected={selected}
      data-pending={pending}
      data-faded={faded}
      aria-pressed={selected}
      onClick={onSelect}
    >
      <span className="card-head">
        <Marker task={task} />
        <span className="strong">{task.key}</span>
        <StatusText task={task} now={now} className="cut card-status" />
      </span>
      <span className="cut">{task.title}</span>
      <span className="cut dim">{cardMeta(task, now)}</span>
    </button>
  );
}
