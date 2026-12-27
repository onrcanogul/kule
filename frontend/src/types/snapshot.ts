// Mirrors internal/snapshot/types.go field by field. Change both, plus
// testdata/snapshot.json, in the same commit.

import type { Language } from '../i18n';

export const TASK_STATUSES = [
  'blocked', 'ready', 'queued', 'running', 'waiting', 'verifying', 'review', 'failed', 'done',
] as const;
export type TaskStatus = (typeof TASK_STATUSES)[number];

export const AGENT_NAMES = ['claude', 'codex'] as const;
export type AgentName = (typeof AGENT_NAMES)[number];

export type ActionId =
  | 'allow' | 'deny' | 'askInTerminal' | 'runVerify' | 'openDiff' | 'retry' | 'openLog'
  | 'openTerminal' | 'restart' | 'stop' | 'startNow' | 'changeAgent' | 'markDone' | 'rerun';

export type RunState = 'idle' | 'running' | 'paused';

export interface PlanSnapshot {
  project: Project;
  projects: Project[];
  problem?: Problem;
  plan: PlanView;
  draft?: PlanDraft;
  manager?: Manager;
  decisions: Decision[]; // oldest first
  workSheet: WorkSheet;
  phases: PhaseView[];
  attention: string[];
  agents: AgentView[];
  unmatchedSessions: UnmatchedSession[];
  approvals: Approvals;
  language: Language;
  collector: { online: boolean; port: number; error?: string };
  environment: {
    kulectlInPath: boolean;
    tmux: boolean;
    notifications: 'granted' | 'denied' | 'unknown' | 'off';
    hooks: Record<AgentName, HookStatus>;
  };
  generatedAt: string;
}

// The Codex conversation that decides what the user's sessions do next.
export interface Manager {
  name?: string;
  auto: boolean; // its messages go out without the user's approval
  listening: boolean; // false: the sessions' hooks cannot take messages yet
  askedAt?: string; // while its answer is awaited
  web: boolean; // a chat on chatgpt.com, the user carries question and answer
  unasked: number; // how much it has not heard yet
  copied: boolean; // the question was handed out
  error?: string;
  relays: Relay[]; // oldest first
}

export interface Relay {
  id: number; // goes back with the answer
  kind: 'report' | 'user' | 'message' | 'note';
  session?: number;
  sessionName?: string;
  text: string;
  status: 'proposed' | 'queued' | 'done' | 'dropped' | 'replaced';
  auto: boolean;
  at: string;
}

// Made by the manager or the user. It stays in the list when it no longer holds.
export interface Decision {
  id: number;
  text: string;
  why?: string;
  by: 'manager' | 'user';
  status: 'holds' | 'changed' | 'takenBack';
  at: string;
  replacedBy?: number; // the id of the one that changed it
}

// The Excel file that says what is done and what is left.
export interface WorkSheet {
  name?: string; // empty while none is connected
  own: boolean; // made by kule, which keeps it up to date
  open: number;
  total: number;
  at?: string; // when it was last changed
  error?: string;
  found: string[]; // files that could be connected
}

// A conversation that can be chosen as the manager.
export interface Conversation {
  id: string;
  name: string;
  dir: string;
  at: string;
}

// A request for new tasks and what came of it. Nothing of it is in the plan
// before the user accepts it.
export interface PlanDraft {
  id: number; // goes back with the answer
  status: 'working' | 'ready' | 'failed';
  request: string;
  startedAt: string;
  error?: string; // with ready: the last change did not work, the proposal still stands
  phases: DraftPhase[];
}

export interface DraftPhase {
  key: string;
  name: string;
  tasks: DraftTask[];
}

export interface DraftTask {
  key: string;
  title: string;
  prompt: string;
  verifyCmd?: string;
  needs: string[]; // empty: the task before it in the phase
}

export type HookStatus = 'missing' | 'waiting' | 'ok';

// What connecting or disconnecting an agent did to its settings file.
export interface HookChange {
  path: string;
  backup?: string;
  changed: boolean;
}

export interface KulectlLink {
  path: string;
  onPath: boolean;
}

export interface Project {
  name: string;
  path: string;
}

export interface Problem {
  kind: 'no_project' | 'project_missing' | 'plan_missing' | 'plan_invalid';
  errors: { file: string; line: number; message: string }[];
}

export interface PlanView {
  name: string;
  runState: RunState;
  maxParallel: number;
  autoAdvance: boolean;
  activeSessions: number;
  doneCount: number;
  totalCount: number;
  startedAt?: string;
  finishedAt?: string;
  changed?: boolean; // do finished tasks belong to this plan? nothing starts before the answer
  pendingCommands?: string[];
}

export interface PhaseView {
  key: string;
  name: string;
  doneCount: number;
  tasks: TaskView[];
}

export interface TaskView {
  key: string;
  title: string;
  status: TaskStatus;
  statusReason?: string;
  since?: string;
  agent: AgentName;
  needs: string[];
  waitingFor?: string;
  mergeHint?: string[];
  branch?: string;
  verifyCmd?: string;
  lastVerify?: { passed: boolean; summary: string; at: string };
  lastEvent?: TaskEvent;
  lastMessage?: string;
  attention?: Attention;
  stale: boolean;
}

export interface TaskEvent {
  at: string;
  kind: string;
  summary: string;
}

export interface Attention {
  kind: 'permission' | 'permission_terminal' | 'turn_ended' | 'session_closed' | 'no_signal' | 'review' | 'failed';
  detail?: string; // for a permission: the whole request, line breaks included
  tool?: string;
  permissionId?: number; // goes back with the answer
  primary: ActionId;
  secondary: ActionId;
  since: string;
  expiresAt?: string;
}

export interface AgentView {
  name: AgentName;
  openSessions: number;
  taskKeys: string[];
}

export interface UnmatchedSession {
  id: number;
  agent: AgentName;
  title?: string;
  cwd: string;
  status: 'running' | 'waiting' | 'idle';
  statusReason?: string;
  stale: boolean;
  startedAt: string;
  lastEventAt: string;
  current: boolean;
  note?: string;
  stepsDone: number;
  stepsTotal: number;
  step?: string;
  lastMessage?: string;
  request?: SessionRequest; // the oldest open one
  outcome?: Outcome; // how its last turn ended; missing while it works
}

export interface Outcome {
  kind: 'asks' | 'waits' | 'done'; // the user has to answer, something else has to happen first, finished
  text: string; // the agent's words it was read from
}

export interface SessionRequest {
  id: number; // goes back with the answer
  tool: string;
  detail: string; // the whole request, line breaks included
  expiresAt: string;
}

export type ApprovalMode = 'ask' | 'safe' | 'all';

// Approvals is what runs without asking, and how the last requests ended.
export interface Approvals {
  mode: ApprovalMode;
  recent: Answered[];
}

export interface Answered {
  id: number;
  taskKey?: string;
  session?: string; // title, for a session outside the plan
  agent: AgentName;
  detail: string;
  decision: 'allow' | 'deny' | 'ask' | 'expired' | 'auto';
  at: string;
}

// SessionDetail is read on demand for the session the user looks at.
export interface SessionDetail {
  branch?: string;
  prompt?: string;
  promptAt?: string;
  reply?: string;
  replyAt?: string;
  recap?: string; // its own summary of the last turn
  ask?: string; // the question it marked as open for the user
  activity?: string;
  steps: SessionStep[];
}

export interface SessionStep {
  text: string;
  status: 'done' | 'active' | 'pending';
}
