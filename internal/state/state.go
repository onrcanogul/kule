package state

import (
	"slices"
	"time"
)

// Kind is a normalized event type, shared by every agent.
type Kind string

const (
	SessionStarted      Kind = "session_started"
	PromptSubmitted     Kind = "prompt_submitted"
	ToolUsed            Kind = "tool_used"
	PermissionRequested Kind = "permission_requested"
	PermissionResolved  Kind = "permission_resolved"
	PermissionExpired   Kind = "permission_expired"
	TurnCompleted       Kind = "turn_completed"
	DoneReported        Kind = "done_reported"
	SessionEnded        Kind = "session_ended"
	VerifyPassed        Kind = "verify_passed"
	VerifyFailed        Kind = "verify_failed"
	VerifyStarted       Kind = "verify_started"
	UserAction          Kind = "user_action"
	DepsSatisfied       Kind = "deps_satisfied"
	DepsChanged         Kind = "deps_changed"
	SlotQueued          Kind = "slot_queued"
	SlotReleased        Kind = "slot_released"
	LaunchFailed        Kind = "launch_failed"
	LaunchSilent        Kind = "launch_silent" // the session is open but no hook has fired
	Ignored             Kind = "ignored"
)

// Kinds lists every event kind.
var Kinds = []Kind{
	SessionStarted, PromptSubmitted, ToolUsed, PermissionRequested, PermissionResolved,
	PermissionExpired, TurnCompleted, DoneReported, SessionEnded, VerifyPassed, VerifyFailed,
	VerifyStarted, UserAction, DepsSatisfied, DepsChanged, SlotQueued, SlotReleased,
	LaunchFailed, LaunchSilent, Ignored,
}

// Action qualifies a UserAction event.
type Action string

const (
	Start     Action = "start"
	Retry     Action = "retry"
	MarkDone  Action = "mark_done"
	Stop      Action = "stop"
	Rerun     Action = "rerun"
	Restart   Action = "restart"
	RunVerify Action = "runVerify"
	Reset     Action = "reset" // the whole plan starts over
)

// Actions lists every user action.
var Actions = []Action{Start, Retry, MarkDone, Stop, Rerun, Restart, RunVerify, Reset}

// Reasons refine a status.
const (
	ReasonPermission         = "permission"
	ReasonPermissionTerminal = "permission_terminal"
	ReasonTurnEnded          = "turn_ended"
	ReasonSessionClosed      = "session_closed"
	ReasonVerifyFailed       = "verify_failed"
	ReasonLaunching          = "launching"
	ReasonLaunchFailed       = "launch_failed"
	ReasonStopped            = "stopped"
	ReasonNoSignal           = "no_signal"
)

// Event is one normalized occurrence.
type Event struct {
	Kind         Kind
	Action       Action // set for UserAction
	AgentSession string // the agent's own session id
	Title        string // what the user calls the session, when the agent says
	Cwd          string
	Tool         string // tool name, when a tool is involved
	Summary      string // one line for the UI
	Question     string // PermissionRequested: everything the user would approve
	Cut          bool   // Question does not hold all of it
	Auto         bool   // a permission request the user's own rule allowed
	Message      string // the agent's last message, when known
	Verify       bool   // DoneReported: a verify command should start now
}

// TaskState is everything the machine knows about a task.
type TaskState struct {
	Status      Status
	Reason      string
	DoneInTurn  bool // the agent reported completion in the current turn
	Since       time.Time
	LastEventAt time.Time
	StartedAt   time.Time
	FinishedAt  time.Time
	LastMessage string
}

// Effect describes a side effect for the caller to perform.
type Effect string

const (
	EffectSchedule          Effect = "Schedule"
	EffectLaunch            Effect = "Launch"
	EffectNotify            Effect = "Notify"
	EffectRunVerify         Effect = "RunVerify"
	EffectUnblockDependents Effect = "UnblockDependents"
	EffectSendPrompt        Effect = "SendPrompt"
	EffectKillSession       Effect = "KillSession"
)

// Transition is one row of the table in docs/04-durum-makinesi.md.
type Transition struct {
	From    []Status
	On      Kind
	Action  Action
	Reasons []string // the row applies only with one of these reasons; empty means any
	When    func(TaskState, Event) bool
	To      Status
	Reason  string
	Effects []Effect
}

func wantsVerify(_ TaskState, ev Event) bool  { return ev.Verify }
func turnStillOpen(t TaskState, _ Event) bool { return !t.DoneInTurn }
func unblock() []Effect                       { return []Effect{EffectUnblockDependents, EffectSchedule} }
func effects(e ...Effect) []Effect            { return e }
func from(s ...Status) []Status               { return s }
func because(r ...string) []string            { return r }

// Transitions is ordered: the first matching row wins.
var Transitions = []Transition{
	{From: from(Blocked, Ready, Queued, Running, Waiting, Verifying, Review, Failed, Done), On: UserAction, Action: Reset, To: Blocked},
	{From: from(Blocked), On: DepsSatisfied, To: Ready, Effects: effects(EffectSchedule)},
	{From: from(Ready, Queued), On: DepsChanged, To: Blocked},
	{From: from(Ready), On: SlotQueued, To: Queued},
	{From: from(Queued), On: SlotReleased, To: Ready},

	{From: from(Blocked, Ready, Queued), On: SessionStarted, To: Running},
	{From: from(Blocked, Ready, Queued), On: UserAction, Action: Start, Reasons: because("", ReasonStopped, ReasonLaunchFailed), To: Ready, Reason: ReasonLaunching, Effects: effects(EffectLaunch)},
	{From: from(Ready), On: LaunchFailed, Reasons: because(ReasonLaunching), To: Ready, Reason: ReasonLaunchFailed, Effects: effects(EffectSchedule)},
	{From: from(Ready), On: LaunchSilent, Reasons: because(ReasonLaunching), To: Waiting, Reason: ReasonNoSignal, Effects: effects(EffectNotify)},
	{From: from(Running), On: LaunchFailed, To: Ready, Reason: ReasonLaunchFailed, Effects: effects(EffectSchedule)},

	{From: from(Running), On: ToolUsed, To: Running},
	{From: from(Running), On: PermissionRequested, To: Waiting, Reason: ReasonPermission, Effects: effects(EffectNotify)},
	{From: from(Running), On: TurnCompleted, When: turnStillOpen, To: Waiting, Reason: ReasonTurnEnded, Effects: effects(EffectNotify)},
	{From: from(Running, Waiting), On: DoneReported, When: wantsVerify, To: Verifying, Effects: effects(EffectRunVerify)},
	{From: from(Running, Waiting), On: DoneReported, To: Review, Effects: effects(EffectNotify)},

	{From: from(Waiting), On: PermissionResolved, To: Running},
	{From: from(Waiting), On: PromptSubmitted, To: Running},
	{From: from(Waiting), On: ToolUsed, Reasons: because(ReasonPermission, ReasonPermissionTerminal, ReasonNoSignal), To: Running},
	{From: from(Waiting), On: SessionStarted, Reasons: because(ReasonSessionClosed, ReasonNoSignal), To: Running},
	{From: from(Waiting), On: PermissionRequested, To: Waiting, Reason: ReasonPermission, Effects: effects(EffectNotify)},
	{From: from(Waiting), On: PermissionExpired, Reasons: because(ReasonPermission), To: Waiting, Reason: ReasonPermissionTerminal},
	{From: from(Waiting), On: TurnCompleted, Reasons: because(ReasonPermission, ReasonPermissionTerminal, ReasonNoSignal), To: Waiting, Reason: ReasonTurnEnded, Effects: effects(EffectNotify)},
	{From: from(Waiting), On: UserAction, Action: Restart, Reasons: because(ReasonSessionClosed), To: Running, Effects: effects(EffectLaunch)},

	{From: from(Running, Waiting), On: SessionEnded, To: Waiting, Reason: ReasonSessionClosed, Effects: effects(EffectNotify)},

	{From: from(Verifying), On: VerifyPassed, To: Done, Effects: unblock()},
	{From: from(Verifying), On: VerifyFailed, To: Failed, Reason: ReasonVerifyFailed, Effects: effects(EffectNotify)},
	{From: from(Waiting, Review), On: UserAction, Action: RunVerify, To: Verifying, Effects: effects(EffectRunVerify)},
	{From: from(Waiting, Review, Failed), On: UserAction, Action: MarkDone, To: Done, Effects: unblock()},
	{From: from(Failed), On: UserAction, Action: Retry, To: Running, Effects: effects(EffectSendPrompt)},
	{From: from(Review, Failed), On: PromptSubmitted, To: Running},
	{From: from(Done), On: UserAction, Action: Rerun, To: Running, Effects: effects(EffectLaunch)},

	{From: from(Running, Waiting, Verifying), On: UserAction, Action: Stop, To: Ready, Reason: ReasonStopped, Effects: effects(EffectKillSession, EffectSchedule)},
	{From: from(Ready), On: UserAction, Action: Stop, Reasons: because(ReasonLaunching), To: Ready, Reason: ReasonStopped, Effects: effects(EffectKillSession, EffectSchedule)},
}

func (tr Transition) matches(t TaskState, ev Event) bool {
	return tr.On == ev.Kind && tr.Action == ev.Action && slices.Contains(tr.From, t.Status) &&
		(len(tr.Reasons) == 0 || slices.Contains(tr.Reasons, t.Reason)) &&
		(tr.When == nil || tr.When(t, ev))
}

// Match returns the table row that applies, or nil.
func Match(t TaskState, ev Event) *Transition {
	for i := range Transitions {
		if Transitions[i].matches(t, ev) {
			return &Transitions[i]
		}
	}
	return nil
}

// fromAgent reports whether the event proves the agent is alive.
func fromAgent(k Kind) bool {
	switch k {
	case SessionStarted, PromptSubmitted, ToolUsed, PermissionRequested, PermissionResolved,
		TurnCompleted, DoneReported, SessionEnded:
		return true
	}
	return false
}

// Reduce applies one event. It is pure: now is supplied by the caller.
func Reduce(t TaskState, ev Event, now time.Time) (TaskState, []Effect) {
	next := t
	tr := Match(t, ev)

	if fromAgent(ev.Kind) {
		next.LastEventAt = now
	}
	if ev.Message != "" {
		next.LastMessage = ev.Message
	}
	switch ev.Kind {
	case DoneReported:
		next.DoneInTurn = true
	case PromptSubmitted, TurnCompleted, SessionStarted:
		next.DoneInTurn = false
	}
	if tr == nil {
		return next, nil
	}

	if ev.Action == Reset {
		return TaskState{Status: tr.To, Since: now}, slices.Clone(tr.Effects)
	}
	next.Status, next.Reason = tr.To, tr.Reason
	if next.Status != t.Status || next.Reason != t.Reason {
		next.Since = now
	}
	if next.Status == Running && t.Status != Running {
		if t.StartedAt.IsZero() || t.Status == Done || t.Status == Ready || t.Status == Queued || t.Status == Blocked {
			next.StartedAt = now
		}
		next.FinishedAt = time.Time{}
		next.LastEventAt = now // a fresh start is not silence
	}
	if next.Status == Done {
		next.FinishedAt = now
	}
	return next, slices.Clone(tr.Effects)
}

// IsAttention reports whether the user is expected to act.
func IsAttention(s Status) bool {
	return s == Waiting || s == Review || s == Failed
}

// HoldsSlot reports whether the status counts against max_parallel.
func HoldsSlot(s Status) bool {
	return s == Running || s == Waiting || s == Verifying
}

// Occupies is HoldsSlot plus tasks whose session is still being opened.
func Occupies(t TaskState) bool {
	return HoldsSlot(t.Status) || (t.Status == Ready && t.Reason == ReasonLaunching)
}

// IsStale reports whether a running task has been silent for at least after.
func IsStale(t TaskState, now time.Time, after time.Duration) bool {
	return t.Status == Running && !t.LastEventAt.IsZero() && now.Sub(t.LastEventAt) >= after
}

// Idle is only for sessions without a task: nothing runs, nothing is asked.
const Idle Status = "idle"

// Listed is a session as the agent's own session list describes it.
type Listed struct {
	AgentSession string
	Title        string
	Cwd          string
	Status       Status // empty when the list does not say
	Reason       string
	At           time.Time // last activity
	Archived     bool
	Host         string // its name in the agent's desktop app, if it is there
}

// Step statuses of an agent's own task list.
const (
	StepDone    = "done"
	StepActive  = "active"
	StepPending = "pending"
)

// Step is one line of the task list an agent keeps while it works.
type Step struct {
	Text   string `json:"text"`
	Status string `json:"status"`
}

// SessionDetail is what a session's own record tells about it.
type SessionDetail struct {
	Branch   string `json:"branch,omitempty"`
	Prompt   string `json:"prompt,omitempty"` // the user's last message
	PromptAt string `json:"promptAt,omitempty"`
	Reply    string `json:"reply,omitempty"` // the agent's last message
	ReplyAt  string `json:"replyAt,omitempty"`
	Recap    string `json:"recap,omitempty"`    // its own summary of the last turn
	Ask      string `json:"ask,omitempty"`      // the question it marked as open for the user
	Activity string `json:"activity,omitempty"` // the last tool it used
	Steps    []Step `json:"steps"`
}

// Watch follows a session that belongs to no task. There is nothing to finish
// or to schedule: it works, asks for permission, or rests.
func Watch(status Status, reason string, on Kind) (Status, string) {
	switch on {
	case PromptSubmitted, ToolUsed, DoneReported, PermissionResolved:
		return Running, ""
	case PermissionRequested:
		return Waiting, ReasonPermissionTerminal
	case TurnCompleted, SessionEnded:
		return Idle, ""
	}
	return status, reason
}
