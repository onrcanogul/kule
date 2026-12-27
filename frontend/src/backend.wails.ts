import { Call, Events } from '@wailsio/runtime';
import type { Backend } from './backend';
import type { ActionId, PlanSnapshot } from './types/snapshot';

// The Go methods live on Service in internal/app/service.go.
const call = <T>(method: string, ...args: unknown[]): Promise<T> => Call.ByName(`kule/internal/app.Service.${method}`, ...args);

export const wailsBackend: Backend = {
  getSnapshot: () => call('GetSnapshot'),
  onSnapshot: (fn) => Events.On('snapshot:changed', (ev: { data: PlanSnapshot }) => fn(ev.data)),
  onSelect: (fn) => Events.On('task:selected', (ev: { data: { taskKey: string; action?: ActionId; session?: number } }) => fn(ev.data.taskKey, ev.data.action, ev.data.session)),
  act: (key, action, permission = 0) => call('Act', key, action, permission),
  getTaskText: (key, kind) => call('GetTaskText', key, kind),
  getTaskEvents: (key, limit) => call('GetTaskEvents', key, limit),
  setMaxParallel: (n) => call('SetMaxParallel', n),
  setAutoAdvance: (on) => call('SetAutoAdvance', on),
  setRunState: (state) => call('SetRunState', state),
  editPlan: () => call('EditPlan'),
  createPlan: () => call('CreatePlan'),
  draftPlan: (text) => call('DraftPlan', text),
  acceptDraft: (id, start) => call('AcceptDraft', id, start),
  dropDraft: (id) => call('DropDraft', id),
  progress: (choice) => call('Progress', choice),
  trustCommands: (commands) => call('TrustCommands', commands),
  addProject: () => call('AddProject'),
  openProject: (path) => call('OpenProject', path),
  removeProject: (path) => call('RemoveProject', path),
  shelveSession: (id, current) => call('ShelveSession', id, current),
  noteSession: (id, note) => call('NoteSession', id, note),
  answerSession: (permission, allow) => call('AnswerSession', permission, allow),
  setApproval: (mode) => call('SetApproval', mode),
  getSessionDetail: (id) => call('GetSessionDetail', id),
  openSession: (id) => call('OpenSession', id),
  installHooks: (agent) => call('InstallHooks', agent),
  uninstallHooks: (agent) => call('UninstallHooks', agent),
  linkKulectl: () => call('LinkKulectl'),
  tryNextPort: () => call('TryNextPort'),
  openNotificationSettings: () => call('OpenNotificationSettings'),
  showMain: (key, action) => call('ShowMain', key, action ?? ''),
  setLanguage: (language) => call('SetLanguage', language),
  showSession: (id) => call('ShowSession', id),
  fitMenu: (height) => call('FitMenu', height),
};
