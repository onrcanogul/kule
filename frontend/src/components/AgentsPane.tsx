import { t } from '../i18n/tr';
import { agentLabel } from '../lib/status';
import { findTask } from '../lib/tasks';
import type { Store, UiState } from '../store';
import type { PlanSnapshot } from '../types/snapshot';
import { Marker, Pane, StatusText } from './primitives';

export function AgentsPane({ snapshot, store, ui, now }: { snapshot: PlanSnapshot; store: Store; ui: UiState; now: Date }) {
  const { selected } = ui;
  const others = snapshot.unmatchedSessions;
  return (
    <Pane title={<span className="dim">{t('agents.title')}</span>}>
      {snapshot.agents.map((agent) => (
        <div className="agent" key={agent.name}>
          <div className="agent-head">
            <span className="phase-name">{agentLabel(agent.name)}</span>
            <span className="dim">{t('agents.open', { n: agent.openSessions + others.filter((x) => x.current && x.agent === agent.name).length })}</span>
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
    </Pane>
  );
}
