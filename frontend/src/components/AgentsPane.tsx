import { t } from '../i18n/tr';
import { agentLabel } from '../lib/status';
import { findTask } from '../lib/tasks';
import type { Store, UiState } from '../store';
import type { PlanSnapshot } from '../types/snapshot';
import { Button, Marker, Pane, StatusText } from './primitives';

export function AgentsPane({ snapshot, store, ui, now }: { snapshot: PlanSnapshot; store: Store; ui: UiState; now: Date }) {
  const { selected } = ui;
  return (
    <Pane title={<span className="dim">{t('agents.title')}</span>}>
      {snapshot.agents.map((agent) => (
        <div className="agent" key={agent.name}>
          <div className="agent-head">
            <span className="phase-name">{agentLabel(agent.name)}</span>
            <span className="dim">{t('agents.open', { n: agent.openSessions })}</span>
          </div>
          {agent.taskKeys.map((key) => {
            const task = findTask(snapshot, key);
            return task && (
              <button type="button" className="agent-task" key={key} data-select={key} data-selected={selected === key} aria-pressed={selected === key} onClick={() => store.select(key)}>
                <Marker task={task} />
                <span className="strong">{key}</span>
                <span className="cut">{task.title}</span>
                <StatusText task={task} now={now} className="cut" />
              </button>
            );
          })}
        </div>
      ))}
      {snapshot.unmatchedSessions.map((x) => (
        <div className="unmatched dim" key={x.id}>
          <span className="cut" title={x.cwd}>{t('agents.unmatched', { cwd: x.cwd })}</span>
          {selected && (
            <Button variant="quiet" title={t('agents.bindTo', { key: selected })} onClick={() => store.run(store.backend.bindSession(x.id, selected))}>
              {t('agents.bind')}
            </Button>
          )}
        </div>
      ))}
    </Pane>
  );
}
