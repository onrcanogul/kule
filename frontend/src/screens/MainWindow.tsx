import { useEffect, useRef } from 'react';
import { AgentsPane } from '../components/AgentsPane';
import { ApprovalPane } from '../components/ApprovalPane';
import { AttentionPane } from '../components/AttentionPane';
import { BoardPane } from '../components/BoardPane';
import { DraftPane } from '../components/DraftPane';
import { ManagerInbox, ManagerPane } from '../components/ManagerPane';
import { HelpPane } from '../components/HelpPane';
import { PlanPane } from '../components/PlanPane';
import { ProblemPane } from '../components/ProblemPane';
import { DecisionsPane, WorkSheetPane } from '../components/RecordPane';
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
import { t } from '../i18n';
import { useKeyboard } from '../keyboard';
import { findSession, managerWaits, needsUser, sessionKey } from '../lib/sessions';
import { openRequests } from '../lib/tasks';
import { selectedTask, useNow, useStore, viewOf, type Store } from '../store';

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
  const view = viewOf(ui);
  const task = selectedTask(ui);
  const session = findSession(snapshot, ui.session);
  const common = { snapshot, store, ui: session ? { ...ui, selected: undefined } : ui, now };
  const sessions = { sessions: snapshot.unmatchedSessions, ...common };
  const calls = snapshot.attention.length > 0 || snapshot.unmatchedSessions.some(needsUser);
  // Following sessions takes a project, not a plan.
  const stuck = problem?.kind === 'no_project' || problem?.kind === 'project_missing';
  return (
    <div className="window">
      <TopBar
        snapshot={snapshot}
        query={ui.query}
        onSearch={store.search}
        searchRef={search}
        project={<ProjectMenu snapshot={snapshot} store={store} />}
        view={view}
        onView={store.setView}
        onSetup={() => store.toggleSetup(true)}
        onDraft={stuck || problem?.kind === 'plan_invalid' ? undefined : store.openDraft}
      />
      <Strips snapshot={snapshot} store={store} ui={ui} />
      {view === 'plan' && !stuck && (ui.drafting || snapshot.draft) && <DraftPane snapshot={snapshot} store={store} now={now} />}
      {problem && (stuck || view === 'plan') && !(problem.kind === 'plan_missing' && (ui.drafting || snapshot.draft)) && <ProblemPane snapshot={snapshot} problem={problem} store={store} />}
      {view === 'sessions' && !stuck && (
        <div className="columns">
          <main className="column">
            {(calls || managerWaits(snapshot) === 0) && <AttentionPane {...common} />}
            <ManagerInbox snapshot={snapshot} store={store} />
            <CurrentSessions {...sessions} />
            <OldSessions {...sessions} />
          </main>
          <div className="column">
            <ManagerPane snapshot={snapshot} store={store} now={now} />
            {(snapshot.manager || snapshot.workSheet.name) && <WorkSheetPane snapshot={snapshot} store={store} now={now} />}
            {(snapshot.manager || snapshot.decisions.length > 0) && <DecisionsPane snapshot={snapshot} store={store} now={now} />}
            <ApprovalPane {...common} />
            {session ? <SessionDetailPane key={session.id} session={session} store={store} now={now} /> : snapshot.unmatchedSessions.length > 0 && <p className="pane-note">{t('session.choose')}</p>}
          </div>
        </div>
      )}
      {view === 'plan' && !problem && (
        <>
          <PlanPane snapshot={snapshot} store={store} />
          {snapshot.plan.changed && <ProgressPane snapshot={snapshot} store={store} />}
          {snapshot.plan.pendingCommands && <TrustPane commands={snapshot.plan.pendingCommands} store={store} />}
        </>
      )}
      {view === 'plan' && snapshot.phases.length > 0 && (
        <div className="columns">
          <main className="column">
            <AttentionPane {...common} />
            <BoardPane {...common} />
          </main>
          <div className="column">
            {ui.viewer ? <ViewerPane viewer={ui.viewer} onClose={store.closeViewer} /> : (
              <>
                <AgentsPane {...common} />
                <ApprovalPane {...common} />
                {task && <TaskDetailPane {...common} task={task} />}
              </>
            )}
          </div>
        </div>
      )}
      <StatusBar snapshot={snapshot} store={store} ui={ui} />
      {ui.setup && <SetupPane snapshot={snapshot} store={store} ui={ui} />}
      {ui.help && <HelpPane notifications={snapshot.environment.notifications} onClose={() => store.toggleHelp(false)} />}
    </div>
  );
}
