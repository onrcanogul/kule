import { useState } from 'react';
import { t } from '../i18n/tr';
import { agentLabel } from '../lib/status';
import { findTask } from '../lib/tasks';
import type { Store, UiState } from '../store';
import type { PlanSnapshot } from '../types/snapshot';
import { Button, Marker, Pane, StatusText } from './primitives';

const FEW = 6; // sessions outside the plan before "show all"

export function AgentsPane({ snapshot, store, ui, now }: { snapshot: PlanSnapshot; store: Store; ui: UiState; now: Date }) {
  const { selected } = ui;
  const [all, setAll] = useState(false);
  const others = snapshot.unmatchedSessions;
  const shown = all ? others : others.slice(0, FEW);
  return (
    <Pane title={<span className="dim">{t('agents.title')}</span>}>
      {snapshot.agents.map((agent) => (
        <div className="agent" key={agent.name}>
          <div className="agent-head">
            <span className="phase-name">{agentLabel(agent.name)}</span>
            <span className="dim">{t('agents.open', { n: agent.openSessions + others.filter((x) => x.agent === agent.name).length })}</span>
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
      {others.length > 0 && (
        <div className="agent">
          <div className="agent-head dim"><span>{t('agents.others')}</span><span>{others.length}</span></div>
          {shown.map((x) => {
            const status = { ...x, lastEvent: { at: x.lastEventAt } };
            const name = x.title || t('agents.untitled', { agent: agentLabel(x.agent), folder: x.cwd.split('/').pop() || x.cwd });
            return (
              <div className="other" key={x.id}>
                <Marker task={status} />
                <span className="cut" title={`${name}\n${x.cwd}`}>{name}</span>
                <span className="other-line">
                  <StatusText task={status} now={now} className="cut" />
                  {x.taskKey ? (
                    <Button variant="quiet" title={t('agents.boundTo', { key: x.taskKey })} aria-label={`${name}: ${t('agents.unbind', { key: x.taskKey })}`} onClick={() => store.run(store.backend.unbindSession(x.id))}>
                      {t('agents.unbind', { key: x.taskKey })}
                    </Button>
                  ) : selected && (
                    <Button variant="quiet" aria-label={`${name}: ${t('agents.bindTo', { key: selected })}`} onClick={() => store.run(store.backend.bindSession(x.id, selected))}>
                      {t('agents.bindTo', { key: selected })}
                    </Button>
                  )}
                </span>
              </div>
            );
          })}
          {others.length > FEW && (
            <Button variant="quiet" aria-expanded={all} onClick={() => setAll(!all)}>{all ? t('agents.fewer') : t('agents.all', { n: others.length })}</Button>
          )}
        </div>
      )}
    </Pane>
  );
}
