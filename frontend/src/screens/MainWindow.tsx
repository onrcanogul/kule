import { useEffect, useRef } from 'react';
import { AgentsPane } from '../components/AgentsPane';
import { ApprovalPane } from '../components/ApprovalPane';
import { AttentionPane } from '../components/AttentionPane';
import { BoardPane } from '../components/BoardPane';
import { HelpPane } from '../components/HelpPane';
import { PlanPane } from '../components/PlanPane';
import { ProblemPane } from '../components/ProblemPane';
import { ProgressPane } from '../components/ProgressPane';
import { ProjectMenu } from '../components/ProjectMenu';
import { SessionDetailPane } from '../components/SessionDetailPane';
import { CurrentSessions, OldSessions } from '../components/SessionsPane';
import { SetupPane } from '../components/SetupPane';
import { StatusBar } from '../components/StatusBar';
import { Strips } from '../components/Strips';
import { TaskDetailPane } from '../components/TaskDetailPane';
import { TopBar } from '../components/TopBar';
import { TrustPane } from '../components/TrustPane';
import { ViewerPane } from '../components/ViewerPane';
import { useKeyboard } from '../keyboard';
import { findSession, sessionKey } from '../lib/sessions';
import { openRequests } from '../lib/tasks';
import { selectedTask, useNow, useStore, type Store } from '../store';

export function MainWindow({ store, fixedNow }: { store: Store; fixedNow?: Date }) {
  const ui = useStore(store);
  const { snapshot } = ui;
  const now = useNow(snapshot, fixedNow);
  const search = useRef<HTMLInputElement>(null);
  useKeyboard(store, search);
  const shown = useRef<string>(undefined);
  useEffect(() => {
    // The first selection is kule's own; the window should open at its top.
    const first = shown.current === undefined;
    const card = ui.session === undefined ? ui.selected : sessionKey(ui.session);
    shown.current = card;
    if (!first) document.querySelector(`[data-card="${CSS.escape(card ?? '')}"]`)?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
  }, [ui.selected, ui.session]);

  const requests = snapshot ? openRequests(snapshot).join() : '';
  const asked = useRef<string>(undefined);
  useEffect(() => {
    // A new request comes with the window; it must not be out of sight there.
    const id = asked.current !== undefined && requests.split(',').find((x) => x && !asked.current!.split(',').includes(x));
    if (snapshot) asked.current = requests;
    if (id) document.querySelector(`[data-request="${id}"]`)?.scrollIntoView({ block: 'nearest' });
  }, [requests, snapshot]);

  if (!snapshot) return <main className="window" aria-busy="true" />;
  const { problem } = snapshot;
  const task = selectedTask(ui);
  const session = findSession(snapshot, ui.session);
  const common = { snapshot, store, ui: session ? { ...ui, selected: undefined } : ui, now };
  const hasPlan = snapshot.phases.length > 0;
  return (
    <div className="window">
      <TopBar
        snapshot={snapshot}
        query={ui.query}
        onSearch={store.search}
        searchRef={search}
        project={<ProjectMenu snapshot={snapshot} store={store} />}
        onSetup={() => store.toggleSetup(true)}
      />
      <Strips snapshot={snapshot} store={store} ui={ui} />
      {problem ? <ProblemPane snapshot={snapshot} problem={problem} store={store} /> : <PlanPane snapshot={snapshot} store={store} />}
      {!problem && snapshot.plan.changed && <ProgressPane snapshot={snapshot} store={store} />}
      {!problem && snapshot.plan.pendingCommands && <TrustPane commands={snapshot.plan.pendingCommands} store={store} />}
      {hasPlan && (
        <div className="columns">
          <main className="column">
            <AttentionPane {...common} />
            <CurrentSessions sessions={snapshot.unmatchedSessions} {...common} />
            <BoardPane {...common} />
            <OldSessions sessions={snapshot.unmatchedSessions} {...common} />
          </main>
          <div className="column">
            {ui.viewer ? <ViewerPane viewer={ui.viewer} onClose={store.closeViewer} /> : (
              <>
                <AgentsPane {...common} />
                <ApprovalPane {...common} />
                {session ? <SessionDetailPane key={session.id} session={session} store={store} now={now} /> : task && <TaskDetailPane {...common} task={task} />}
              </>
            )}
          </div>
        </div>
      )}
      <StatusBar snapshot={snapshot} ui={ui} />
      {ui.setup && <SetupPane snapshot={snapshot} store={store} ui={ui} />}
      {ui.help && <HelpPane notifications={snapshot.environment.notifications} onClose={() => store.toggleHelp(false)} />}
    </div>
  );
}
