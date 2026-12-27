import type { Backend } from './backend';
import type { PlanSnapshot } from './types/snapshot';

// createFakeBackend serves a fixed snapshot. Plan controls change it locally;
// everything else is only logged.
export function createFakeBackend(initial: PlanSnapshot, log: (...args: unknown[]) => void = console.log): Backend {
  let snap = initial;
  const listeners = new Set<(s: PlanSnapshot) => void>();
  const setPlan = async (patch: Partial<PlanSnapshot['plan']>) => {
    snap = { ...snap, plan: { ...snap.plan, ...patch } };
    listeners.forEach((fn) => fn(snap));
  };
  const note = (name: string) => async (...args: unknown[]) => log(name, ...args);
  return {
    getSnapshot: async () => snap,
    onSnapshot: (fn) => {
      listeners.add(fn);
      return () => listeners.delete(fn);
    },
    onSelect: () => () => {},
    act: note('act'),
    getTaskText: async (_, kind) => (kind === 'log' ? '--- FAIL: TestDaily\n--- FAIL: TestEmpty\nFAIL\n' : '--- a/x.go\n+++ b/x.go\n@@ -1,2 +1,2 @@\n package x\n-old\n+new\n'),
    getTaskEvents: async () => [],
    setMaxParallel: (maxParallel) => setPlan({ maxParallel }),
    setAutoAdvance: (autoAdvance) => setPlan({ autoAdvance }),
    setRunState: (runState) => setPlan({ runState }),
    setLanguage: async (language) => { snap = { ...snap, language }; listeners.forEach((fn) => fn(snap)); },
    editPlan: note('editPlan'),
    createPlan: note('createPlan'),
    draftPlan: note('draftPlan'),
    acceptDraft: note('acceptDraft'),
    dropDraft: note('dropDraft'),
    trustCommands: note('trustCommands'),
    progress: async (choice) => { log('progress', choice); await setPlan({ changed: choice === 'ask' }); },
    addProject: note('addProject'),
    openProject: note('openProject'),
    removeProject: note('removeProject'),
    shelveSession: note('shelveSession'),
    noteSession: note('noteSession'),
    answerSession: note('answerSession'),
    setApproval: note('setApproval'),
    conversations: async () => [
      { id: 'c1', name: 'shop roadmap', dir: '~/code/shop-api', at: '2026-12-27T09:00:00Z' },
      { id: 'c2', name: 'docker notes', dir: '~/notes', at: '2026-12-20T09:00:00Z' },
    ],
    connectManager: note('connectManager'),
    disconnectManager: note('disconnectManager'),
    setManagerAuto: note('setManagerAuto'),
    tellManager: note('tellManager'),
    answerRelay: note('answerRelay'),
    managerQuestion: async () => 'what comes next?',
    openManagerChat: note('openManagerChat'),
    takeManagerAnswer: note('takeManagerAnswer'),
    addDecision: note('addDecision'),
    takeBackDecision: note('takeBackDecision'),
    decisionsFile: async () => '# decisions',
    useWorkSheet: note('useWorkSheet'),
    dropWorkSheet: note('dropWorkSheet'),
    openWorkSheet: note('openWorkSheet'),
    copy: note('copy'),
    paste: async () => '{}',
    getSessionDetail: async () => ({
      branch: 'main', activity: 'Bash: run the tests', prompt: 'add the tests too', reply: 'i fixed the payment flow and am writing the tests now.',
      steps: [{ text: 'look into the flow', status: 'done' }, { text: 'write the tests', status: 'active' }, { text: 'run them all', status: 'pending' }],
    }),
    openSession: note('openSession'),
    installHooks: async (agent) => { log('installHooks', agent); return { path: `~/.${agent}/hooks.json`, backup: `~/.${agent}/hooks.json.kule-backup-1`, changed: true }; },
    uninstallHooks: async (agent) => { log('uninstallHooks', agent); return { path: `~/.${agent}/hooks.json`, changed: true }; },
    linkKulectl: async () => { log('linkKulectl'); return { path: '~/.local/bin/kulectl', onPath: false }; },
    tryNextPort: note('tryNextPort'),
    openNotificationSettings: note('openNotificationSettings'),
    showMain: note('showMain'),
    showSession: note('showSession'),
    fitMenu: async () => {},
  };
}
