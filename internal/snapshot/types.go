package snapshot

import "kule/internal/state"

// The types in this file mirror frontend/src/types/snapshot.ts field by field.
// Change both, plus testdata/snapshot.json, in the same commit.

type TaskStatus = state.Status

type ActionID string

const (
	ActionAllow         ActionID = "allow"
	ActionDeny          ActionID = "deny"
	ActionAskInTerminal ActionID = "askInTerminal"
	ActionRunVerify     ActionID = "runVerify"
	ActionOpenDiff      ActionID = "openDiff"
	ActionRetry         ActionID = "retry"
	ActionOpenLog       ActionID = "openLog"
	ActionOpenTerminal  ActionID = "openTerminal"
	ActionRestart       ActionID = "restart"
	ActionStop          ActionID = "stop"
	ActionStartNow      ActionID = "startNow"
	ActionChangeAgent   ActionID = "changeAgent"
	ActionMarkDone      ActionID = "markDone"
	ActionRerun         ActionID = "rerun"
)

type PlanSnapshot struct {
	Project     Project            `json:"project"`
	Projects    []Project          `json:"projects"`
	Problem     *Problem           `json:"problem,omitempty"`
	Plan        Plan               `json:"plan"`
	Draft       *Draft             `json:"draft,omitempty"`
	Manager     *Manager           `json:"manager,omitempty"`
	Decisions   []Decision         `json:"decisions"` // oldest first
	WorkSheet   WorkSheet          `json:"workSheet"`
	Phases      []PhaseView        `json:"phases"`
	Attention   []string           `json:"attention"`
	Agents      []AgentView        `json:"agents"`
	Unmatched   []UnmatchedSession `json:"unmatchedSessions"`
	Approvals   Approvals          `json:"approvals"`
	Language    string             `json:"language"` // en or tr
	Collector   Collector          `json:"collector"`
	Environment Environment        `json:"environment"`
	GeneratedAt string             `json:"generatedAt"`
}

type Project struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// Draft is a request for new tasks and what came of it. Nothing of it is in the
// plan before the user accepts it.
type Draft struct {
	ID        int64        `json:"id"` // goes back with the answer
	Status    DraftStatus  `json:"status"`
	Request   string       `json:"request"`
	StartedAt string       `json:"startedAt"`
	Error     string       `json:"error,omitempty"`
	Phases    []DraftPhase `json:"phases"`
}

type DraftStatus string

const (
	DraftWorking DraftStatus = "working"
	DraftReady   DraftStatus = "ready"
	DraftFailed  DraftStatus = "failed"
)

type DraftPhase struct {
	Key   string      `json:"key"`
	Name  string      `json:"name"`
	Tasks []DraftTask `json:"tasks"`
}

type DraftTask struct {
	Key       string   `json:"key"`
	Title     string   `json:"title"`
	Prompt    string   `json:"prompt"`
	VerifyCmd string   `json:"verifyCmd,omitempty"`
	Needs     []string `json:"needs"`
}

// Manager is the conversation that decides what the user's sessions do next.
type Manager struct {
	Name string `json:"name,omitempty"`
	Auto bool   `json:"auto"` // its messages go out without the user's approval
	// Listening is false when the sessions' hooks cannot take messages yet.
	Listening bool   `json:"listening"`
	AskedAt   string `json:"askedAt,omitempty"` // while its answer is awaited
	// Web is a chat on chatgpt.com: the user carries the question there and the
	// answer back. Unasked is how much it has not heard yet.
	Web     bool    `json:"web"`
	Unasked int     `json:"unasked"`
	Copied  bool    `json:"copied"` // the question was handed out
	Error   string  `json:"error,omitempty"`
	Relays  []Relay `json:"relays"` // oldest first
}

type Relay struct {
	ID          int64  `json:"id"` // goes back with the answer
	Kind        string `json:"kind"`
	Session     int64  `json:"session,omitempty"`
	SessionName string `json:"sessionName,omitempty"`
	Text        string `json:"text"`
	Status      string `json:"status"`
	Auto        bool   `json:"auto"`
	At          string `json:"at"`
}

// Decision was made by the manager or the user. It stays in the list when it no
// longer holds.
type Decision struct {
	ID         int64          `json:"id"`
	Text       string         `json:"text"`
	Why        string         `json:"why,omitempty"`
	By         DecisionBy     `json:"by"`
	Status     DecisionStatus `json:"status"`
	At         string         `json:"at"`
	ReplacedBy int64          `json:"replacedBy,omitempty"` // the id of the one that changed it
}

type DecisionBy string

const (
	ByManager DecisionBy = "manager"
	ByUser    DecisionBy = "user"
)

type DecisionStatus string

const (
	DecisionHolds     DecisionStatus = "holds"
	DecisionChanged   DecisionStatus = "changed"
	DecisionTakenBack DecisionStatus = "takenBack"
)

// WorkSheet is the Excel file that says what is done and what is left.
type WorkSheet struct {
	Name  string   `json:"name,omitempty"` // empty while none is connected
	Own   bool     `json:"own"`            // made by kule, which keeps it up to date
	Open  int      `json:"open"`
	Total int      `json:"total"`
	At    string   `json:"at,omitempty"` // when it was last changed
	Error string   `json:"error,omitempty"`
	Found []string `json:"found"` // files that could be connected
}

// Conversation can be chosen as the manager.
type Conversation struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Dir  string `json:"dir"`
	At   string `json:"at"`
}

// Problem explains why a plan cannot be shown or reloaded. Running tasks are
// still listed when an edited plan file is broken.
type Problem struct {
	Kind   ProblemKind `json:"kind"`
	Errors []PlanError `json:"errors"`
}

type ProblemKind string

const (
	ProblemNoProject      ProblemKind = "no_project"
	ProblemProjectMissing ProblemKind = "project_missing"
	ProblemPlanMissing    ProblemKind = "plan_missing"
	ProblemPlanInvalid    ProblemKind = "plan_invalid"
)

type PlanError struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Message string `json:"message"`
}

type Plan struct {
	Name           string `json:"name"`
	RunState       string `json:"runState"`
	MaxParallel    int    `json:"maxParallel"`
	AutoAdvance    bool   `json:"autoAdvance"`
	ActiveSessions int    `json:"activeSessions"`
	DoneCount      int    `json:"doneCount"`
	TotalCount     int    `json:"totalCount"`
	StartedAt      string `json:"startedAt,omitempty"`
	FinishedAt     string `json:"finishedAt,omitempty"`
	// Changed asks the user whether finished tasks belong to this plan; until
	// then no task starts.
	Changed bool `json:"changed,omitempty"`
	// PendingCommands lists verify commands the user has not approved yet.
	PendingCommands []string `json:"pendingCommands,omitempty"`
}

type PhaseView struct {
	Key       string     `json:"key"`
	Name      string     `json:"name"`
	DoneCount int        `json:"doneCount"`
	Tasks     []TaskView `json:"tasks"`
}

type TaskView struct {
	Key          string        `json:"key"`
	Title        string        `json:"title"`
	Status       TaskStatus    `json:"status"`
	StatusReason string        `json:"statusReason,omitempty"`
	Since        string        `json:"since,omitempty"`
	Agent        string        `json:"agent"`
	Needs        []string      `json:"needs"`
	WaitingFor   string        `json:"waitingFor,omitempty"`
	MergeHint    []string      `json:"mergeHint,omitempty"`
	Branch       string        `json:"branch,omitempty"`
	VerifyCmd    string        `json:"verifyCmd,omitempty"`
	LastVerify   *VerifyResult `json:"lastVerify,omitempty"`
	LastEvent    *TaskEvent    `json:"lastEvent,omitempty"`
	LastMessage  string        `json:"lastMessage,omitempty"`
	Attention    *Attention    `json:"attention,omitempty"`
	Stale        bool          `json:"stale"`
}

type VerifyResult struct {
	Passed  bool   `json:"passed"`
	Summary string `json:"summary"`
	At      string `json:"at"`
}

type TaskEvent struct {
	At      string `json:"at"`
	Kind    string `json:"kind"`
	Summary string `json:"summary"`
}

type AttentionKind string

const (
	AttentionPermission         AttentionKind = "permission"
	AttentionPermissionTerminal AttentionKind = "permission_terminal"
	AttentionTurnEnded          AttentionKind = "turn_ended"
	AttentionSessionClosed      AttentionKind = "session_closed"
	AttentionNoSignal           AttentionKind = "no_signal"
	AttentionReview             AttentionKind = "review"
	AttentionFailed             AttentionKind = "failed"
)

type Attention struct {
	Kind   AttentionKind `json:"kind"`
	Detail string        `json:"detail,omitempty"` // for a permission: the whole request, line breaks included
	Tool   string        `json:"tool,omitempty"`
	// PermissionID goes back with the answer, so that it cannot reach a
	// request the user has not seen.
	PermissionID int64    `json:"permissionId,omitempty"`
	Primary      ActionID `json:"primary"`
	Secondary    ActionID `json:"secondary"`
	Since        string   `json:"since"`
	ExpiresAt    string   `json:"expiresAt,omitempty"`
}

type AgentView struct {
	Name         string   `json:"name"`
	OpenSessions int      `json:"openSessions"`
	TaskKeys     []string `json:"taskKeys"` // missing | waiting | ok
}

type UnmatchedSession struct {
	ID           int64        `json:"id"`
	Agent        string       `json:"agent"`
	Title        string       `json:"title,omitempty"`
	Cwd          string       `json:"cwd"`
	Status       state.Status `json:"status"` // waiting, running or idle
	StatusReason string       `json:"statusReason,omitempty"`
	Stale        bool         `json:"stale"`
	StartedAt    string       `json:"startedAt"`
	LastEventAt  string       `json:"lastEventAt"`
	Current      bool         `json:"current"` // false among the old ones
	Note         string       `json:"note,omitempty"`
	StepsDone    int          `json:"stepsDone"`
	StepsTotal   int          `json:"stepsTotal"`
	Step         string       `json:"step,omitempty"` // what it is doing now
	LastMessage  string       `json:"lastMessage,omitempty"`
	// Request is the oldest open one.
	Request *SessionRequest `json:"request,omitempty"`
	// Outcome is how its last turn ended; missing while it works.
	Outcome *Outcome `json:"outcome,omitempty"`
}

// NeedsUser reports whether the session cannot go on without the user.
func (x UnmatchedSession) NeedsUser() bool {
	return x.Status == state.Waiting || x.Current && x.Outcome != nil && x.Outcome.Kind == state.OutcomeAsks
}

type Outcome struct {
	Kind string `json:"kind"` // asks, waits or done
	Text string `json:"text"` // the agent's words it was read from
}

// SessionRequest is a permission request that can be answered from kule.
type SessionRequest struct {
	ID        int64  `json:"id"` // goes back with the answer
	Tool      string `json:"tool"`
	Detail    string `json:"detail"` // the whole request, line breaks included
	ExpiresAt string `json:"expiresAt"`
}

// Approvals is what runs without asking, and how the last requests ended.
type Approvals struct {
	Mode   string     `json:"mode"` // ask, safe or all
	Recent []Answered `json:"recent"`
}

type Answered struct {
	ID       int64  `json:"id"`
	TaskKey  string `json:"taskKey,omitempty"`
	Session  string `json:"session,omitempty"` // title, for a session outside the plan
	Agent    string `json:"agent"`
	Detail   string `json:"detail"`
	Decision string `json:"decision"` // allow, deny, ask, expired or auto
	At       string `json:"at"`
}

type Collector struct {
	Online bool   `json:"online"`
	Port   int    `json:"port"`
	Error  string `json:"error,omitempty"`
}

type Environment struct {
	KulectlInPath bool   `json:"kulectlInPath"`
	Tmux          bool   `json:"tmux"`
	Notifications string `json:"notifications"` // granted | denied | unknown | off
	// Hooks says for every supported agent whether it is connected to kule.
	Hooks map[string]HookStatus `json:"hooks"`
}

type HookStatus string

const (
	HookMissing HookStatus = "missing" // not in the agent's settings
	HookWaiting HookStatus = "waiting" // written there, nothing heard yet
	HookOK      HookStatus = "ok"
)

// HookChange says what connecting or disconnecting did to a settings file.
type HookChange struct {
	Path    string `json:"path"`
	Backup  string `json:"backup,omitempty"`
	Changed bool   `json:"changed"`
}

// KulectlLink says where kulectl was put for use in a terminal.
type KulectlLink struct {
	Path   string `json:"path"`
	OnPath bool   `json:"onPath"` // false: the user has to add the directory to PATH
}
