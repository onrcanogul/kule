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
    editPlan: note('editPlan'),
    createPlan: note('createPlan'),
    trustCommands: note('trustCommands'),
    progress: async (choice) => { log('progress', choice); await setPlan({ changed: choice === 'ask' }); },
    addProject: note('addProject'),
    openProject: note('openProject'),
    removeProject: note('removeProject'),
    shelveSession: note('shelveSession'),
    noteSession: note('noteSession'),
    answerSession: note('answerSession'),
    setApproval: note('setApproval'),
    getSessionDetail: async () => ({
      branch: 'main', activity: 'Bash: testleri çalıştır', prompt: 'testleri de ekle', reply: 'ödeme akışını düzelttim, şimdi testleri yazıyorum.',
      steps: [{ text: 'akışı incele', status: 'done' }, { text: 'testleri yaz', status: 'active' }, { text: 'hepsini çalıştır', status: 'pending' }],
    }),
    openSession: note('openSession'),
    installHooks: async (agent) => { log('installHooks', agent); return { path: `~/.${agent}/hooks.json`, backup: `~/.${agent}/hooks.json.kule-yedek-1`, changed: true }; },
    uninstallHooks: async (agent) => { log('uninstallHooks', agent); return { path: `~/.${agent}/hooks.json`, changed: true }; },
    linkKulectl: async () => { log('linkKulectl'); return { path: '~/.local/bin/kulectl', onPath: false }; },
    tryNextPort: note('tryNextPort'),
    showMain: note('showMain'),
    showSession: note('showSession'),
    fitMenu: async () => {},
  };
}
