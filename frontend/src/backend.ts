import type { Language } from './i18n';
import type { ActionId, AgentName, ApprovalMode, Conversation, HookChange, KulectlLink, PlanSnapshot, RunState, SessionDetail, TaskEvent } from './types/snapshot';

// Backend is everything the UI may ask of the Go side. The live one talks to
// Wails; tests and the gallery use createFakeBackend.
export interface Backend {
  getSnapshot(): Promise<PlanSnapshot>;
  onSnapshot(fn: (snap: PlanSnapshot) => void): () => void;
  onSelect(fn: (taskKey: string, action?: ActionId, session?: number) => void): () => void;
  setLanguage(language: Language): Promise<void>;
  showSession(id: number): Promise<void>; // in the main window
  // permission is the id of the request the user was looking at.
  act(taskKey: string, action: ActionId, permission?: number): Promise<void>;
  getTaskText(taskKey: string, kind: 'diff' | 'log'): Promise<string>;
  getTaskEvents(taskKey: string, limit: number): Promise<TaskEvent[]>;
  setMaxParallel(n: number): Promise<void>;
  setAutoAdvance(on: boolean): Promise<void>;
  setRunState(state: Exclude<RunState, 'idle'>): Promise<void>;
  editPlan(): Promise<void>;
  createPlan(): Promise<void>;
  // draftPlan has a request split into tasks, or changes the proposal on screen.
  draftPlan(text: string): Promise<void>;
  acceptDraft(id: number, start: boolean): Promise<void>;
  dropDraft(id: number): Promise<void>;
  // trustCommands approves exactly the commands the user was shown.
  trustCommands(commands: string[]): Promise<void>;
  // progress decides what becomes of finished tasks.
  progress(choice: 'ask' | 'keep' | 'reset'): Promise<void>;
  addProject(): Promise<void>;
  openProject(path: string): Promise<void>;
  removeProject(path: string): Promise<void>;
  // shelveSession lists a session with the current or with the old ones.
  shelveSession(id: number, current: boolean): Promise<void>;
  noteSession(id: number, note: string): Promise<void>;
  // answerSession answers the request with this id, of a session outside the plan.
  answerSession(permission: number, allow: boolean): Promise<void>;
  setApproval(mode: ApprovalMode): Promise<void>;
  // conversations lists what can be connected as the manager; without a thread
  // a new conversation starts, or link is a chat on chatgpt.com.
  conversations(): Promise<Conversation[]>;
  connectManager(thread: string, name: string, brief: string, link: string): Promise<void>;
  disconnectManager(): Promise<void>;
  setManagerAuto(on: boolean): Promise<void>;
  // tellManager with an empty text tries again to send what is waiting.
  tellManager(text: string): Promise<void>;
  // answerRelay: "taken" says that the user passes the message on themselves.
  answerRelay(id: number, answer: 'send' | 'drop' | 'taken'): Promise<void>;
  // The user takes managerQuestion to the chat on chatgpt.com and brings its
  // answer back.
  managerQuestion(): Promise<string>;
  openManagerChat(): Promise<void>;
  takeManagerAnswer(text: string): Promise<void>;
  addDecision(text: string): Promise<void>;
  // takeBackDecision with back false lets the decision hold again.
  takeBackDecision(id: number, back: boolean): Promise<void>;
  decisionsFile(): Promise<string>;
  // useWorkSheet connects an Excel file of the project; without a name kule
  // makes one.
  useWorkSheet(name: string): Promise<void>;
  dropWorkSheet(): Promise<void>;
  openWorkSheet(): Promise<void>;
  copy(text: string): Promise<void>;
  paste(): Promise<string>;
  getSessionDetail(id: number): Promise<SessionDetail>;
  // openSession shows the session in the agent's own app.
  openSession(id: number): Promise<void>;
  installHooks(agent: AgentName): Promise<HookChange>;
  uninstallHooks(agent: AgentName): Promise<HookChange>;
  linkKulectl(): Promise<KulectlLink>;
  tryNextPort(): Promise<void>;
  openNotificationSettings(): Promise<void>;
  // showMain opens the main window, selects the task and runs action there.
  showMain(taskKey: string, action?: ActionId): Promise<void>;
  fitMenu(height: number): Promise<void>;
}
