package state

import (
	"slices"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 27, 11, 0, 0, 0, time.UTC)

// TestTransitionTable restates docs/04-durum-makinesi.md independently of the
// Transitions variable.
func TestTransitionTable(t *testing.T) {
	act := func(a Action) Event { return Event{Kind: UserAction, Action: a} }
	on := func(k Kind) Event { return Event{Kind: k} }
	st := func(s Status, reason ...string) TaskState {
		ts := TaskState{Status: s}
		if len(reason) > 0 {
			ts.Reason = reason[0]
		}
		return ts
	}
	unblocks := []Effect{EffectUnblockDependents, EffectSchedule}
	tests := []struct {
		name    string
		in      TaskState
		ev      Event
		to      Status
		reason  string
		effects []Effect
	}{
		{"finished reset", st(Done), act(Reset), Blocked, "", nil},
		{"waiting reset", st(Waiting, ReasonPermission), act(Reset), Blocked, "", nil},
		{"blocked deps", st(Blocked), on(DepsSatisfied), Ready, "", []Effect{EffectSchedule}},
		{"ready deps changed", st(Ready), on(DepsChanged), Blocked, "", nil},
		{"queued deps changed", st(Queued), on(DepsChanged), Blocked, "", nil},
		{"ready queued", st(Ready), on(SlotQueued), Queued, "", nil},
		{"queued released", st(Queued), on(SlotReleased), Ready, "", nil},
		{"ready session", st(Ready), on(SessionStarted), Running, "", nil},
		{"queued session", st(Queued), on(SessionStarted), Running, "", nil},
		{"blocked session", st(Blocked), on(SessionStarted), Running, "", nil},
		{"ready start", st(Ready), act(Start), Ready, ReasonLaunching, []Effect{EffectLaunch}},
		{"queued start", st(Queued), act(Start), Ready, ReasonLaunching, []Effect{EffectLaunch}},
		{"blocked start", st(Blocked), act(Start), Ready, ReasonLaunching, []Effect{EffectLaunch}},
		{"launch failed", st(Ready, ReasonLaunching), on(LaunchFailed), Ready, ReasonLaunchFailed, []Effect{EffectSchedule}},
		{"relaunch failed", st(Running), on(LaunchFailed), Ready, ReasonLaunchFailed, []Effect{EffectSchedule}},
		{"running tool", st(Running), on(ToolUsed), Running, "", nil},
		{"running permission", st(Running), on(PermissionRequested), Waiting, ReasonPermission, []Effect{EffectNotify}},
		{"running turn", st(Running), on(TurnCompleted), Waiting, ReasonTurnEnded, []Effect{EffectNotify}},
		{"running turn after done", TaskState{Status: Running, DoneInTurn: true}, on(TurnCompleted), Running, "", nil},
		{"running done verify", st(Running), Event{Kind: DoneReported, Verify: true}, Verifying, "", []Effect{EffectRunVerify}},
		{"running done review", st(Running), on(DoneReported), Review, "", []Effect{EffectNotify}},
		{"waiting done verify", st(Waiting, ReasonPermission), Event{Kind: DoneReported, Verify: true}, Verifying, "", []Effect{EffectRunVerify}},
		{"waiting done review", st(Waiting, ReasonPermission), on(DoneReported), Review, "", []Effect{EffectNotify}},
		{"waiting resolved", st(Waiting, ReasonPermission), on(PermissionResolved), Running, "", nil},
		{"waiting prompt", st(Waiting, ReasonTurnEnded), on(PromptSubmitted), Running, "", nil},
		{"permission given in terminal", st(Waiting, ReasonPermission), on(ToolUsed), Running, "", nil},
		{"expired permission given in terminal", st(Waiting, ReasonPermissionTerminal), on(ToolUsed), Running, "", nil},
		{"tool while turn ended", st(Waiting, ReasonTurnEnded), on(ToolUsed), Waiting, ReasonTurnEnded, nil},
		{"launch without a word", st(Ready, ReasonLaunching), on(LaunchSilent), Waiting, ReasonNoSignal, []Effect{EffectNotify}},
		{"late first word", st(Waiting, ReasonNoSignal), on(SessionStarted), Running, "", nil},
		{"late first tool", st(Waiting, ReasonNoSignal), on(ToolUsed), Running, "", nil},
		{"late first turn", st(Waiting, ReasonNoSignal), on(TurnCompleted), Waiting, ReasonTurnEnded, []Effect{EffectNotify}},
		{"session reopened", st(Waiting, ReasonSessionClosed), on(SessionStarted), Running, "", nil},
		{"second permission", st(Waiting, ReasonTurnEnded), on(PermissionRequested), Waiting, ReasonPermission, []Effect{EffectNotify}},
		{"permission expired", st(Waiting, ReasonPermission), on(PermissionExpired), Waiting, ReasonPermissionTerminal, nil},
		{"turn ends on permission", st(Waiting, ReasonPermission), on(TurnCompleted), Waiting, ReasonTurnEnded, []Effect{EffectNotify}},
		{"restart", st(Waiting, ReasonSessionClosed), act(Restart), Running, "", []Effect{EffectLaunch}},
		{"running session ended", st(Running), on(SessionEnded), Waiting, ReasonSessionClosed, []Effect{EffectNotify}},
		{"waiting session ended", st(Waiting, ReasonTurnEnded), on(SessionEnded), Waiting, ReasonSessionClosed, []Effect{EffectNotify}},
		{"verify passed", st(Verifying), on(VerifyPassed), Done, "", unblocks},
		{"verify failed", st(Verifying), on(VerifyFailed), Failed, ReasonVerifyFailed, []Effect{EffectNotify}},
		{"review verify", st(Review), act(RunVerify), Verifying, "", []Effect{EffectRunVerify}},
		{"waiting verify", st(Waiting, ReasonTurnEnded), act(RunVerify), Verifying, "", []Effect{EffectRunVerify}},
		{"waiting mark done", st(Waiting, ReasonTurnEnded), act(MarkDone), Done, "", unblocks},
		{"review mark done", st(Review), act(MarkDone), Done, "", unblocks},
		{"failed mark done", st(Failed, ReasonVerifyFailed), act(MarkDone), Done, "", unblocks},
		{"failed retry", st(Failed, ReasonVerifyFailed), act(Retry), Running, "", []Effect{EffectSendPrompt}},
		{"review prompt", st(Review), on(PromptSubmitted), Running, "", nil},
		{"failed prompt", st(Failed, ReasonVerifyFailed), on(PromptSubmitted), Running, "", nil},
		{"done rerun", st(Done), act(Rerun), Running, "", []Effect{EffectLaunch}},
		{"running stop", st(Running), act(Stop), Ready, ReasonStopped, []Effect{EffectKillSession, EffectSchedule}},
		{"waiting stop", st(Waiting, ReasonPermission), act(Stop), Ready, ReasonStopped, []Effect{EffectKillSession, EffectSchedule}},
		{"verifying stop", st(Verifying), act(Stop), Ready, ReasonStopped, []Effect{EffectKillSession, EffectSchedule}},
		{"launching stop", st(Ready, ReasonLaunching), act(Stop), Ready, ReasonStopped, []Effect{EffectKillSession, EffectSchedule}},
	}
	covered := map[*Transition]bool{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if row := Match(tt.in, tt.ev); row != nil {
				covered[row] = true
			}
			got, eff := Reduce(tt.in, tt.ev, t0)
			if got.Status != tt.to || got.Reason != tt.reason {
				t.Errorf("got %s/%s, want %s/%s", got.Status, got.Reason, tt.to, tt.reason)
			}
			if !slices.Equal(eff, tt.effects) {
				t.Errorf("effects = %v, want %v", eff, tt.effects)
			}
		})
	}
	for i := range Transitions {
		if !covered[&Transitions[i]] {
			t.Errorf("row %d (%v on %s %s) has no test", i, Transitions[i].From, Transitions[i].On, Transitions[i].Action)
		}
	}
}

// TestUnlistedPairsChangeNothing walks every status, reason and event.
func TestUnlistedPairsChangeNothing(t *testing.T) {
	reasons := []string{"", ReasonPermission, ReasonPermissionTerminal, ReasonTurnEnded, ReasonSessionClosed,
		ReasonVerifyFailed, ReasonLaunching, ReasonLaunchFailed, ReasonStopped}
	var events []Event
	for _, k := range Kinds {
		if k != UserAction {
			events = append(events, Event{Kind: k})
		}
	}
	for _, a := range Actions {
		events = append(events, Event{Kind: UserAction, Action: a})
	}
	for _, s := range Statuses {
		for _, r := range reasons {
			for _, ev := range events {
				in := TaskState{Status: s, Reason: r, Since: t0}
				if Match(in, ev) != nil {
					continue
				}
				got, eff := Reduce(in, ev, t0.Add(time.Minute))
				if got.Status != s || got.Reason != r || got.Since != t0 || eff != nil {
					t.Errorf("%s/%s on %s %s: got %s/%s %v", s, r, ev.Kind, ev.Action, got.Status, got.Reason, eff)
				}
			}
		}
	}
}

func TestReplay(t *testing.T) {
	steps := []struct {
		ev   Event
		want Status
	}{
		{Event{Kind: DepsSatisfied}, Ready},
		{Event{Kind: UserAction, Action: Start}, Ready},
		{Event{Kind: SessionStarted}, Running},
		{Event{Kind: PromptSubmitted}, Running},
		{Event{Kind: PermissionRequested}, Waiting},
		{Event{Kind: PermissionResolved}, Running},
		{Event{Kind: ToolUsed}, Running},
		{Event{Kind: DoneReported, Verify: true}, Verifying},
		{Event{Kind: VerifyFailed}, Failed},
		{Event{Kind: UserAction, Action: Retry}, Running},
		{Event{Kind: TurnCompleted, Message: "old turn"}, Running}, // the turn that reported done
		{Event{Kind: PromptSubmitted}, Running},
		{Event{Kind: DoneReported, Verify: true}, Verifying},
		{Event{Kind: TurnCompleted, Message: "fixed"}, Verifying},
		{Event{Kind: VerifyPassed}, Done},
		{Event{Kind: SessionEnded}, Done},
	}
	ts, now := TaskState{Status: Blocked}, t0
	for i, step := range steps {
		now = now.Add(time.Second)
		ts, _ = Reduce(ts, step.ev, now)
		if ts.Status != step.want {
			t.Fatalf("step %d (%s): %s, want %s", i, step.ev.Kind, ts.Status, step.want)
		}
	}
	if ts.LastMessage != "fixed" || ts.FinishedAt != t0.Add(15*time.Second) || ts.StartedAt != t0.Add(3*time.Second) {
		t.Fatalf("final state: %+v", ts)
	}
}

func TestHelpers(t *testing.T) {
	attention := []Status{Waiting, Review, Failed}
	slots := []Status{Running, Waiting, Verifying}
	for _, s := range Statuses {
		if IsAttention(s) != slices.Contains(attention, s) {
			t.Errorf("IsAttention(%s)", s)
		}
		if HoldsSlot(s) != slices.Contains(slots, s) {
			t.Errorf("HoldsSlot(%s)", s)
		}
	}
	if !Occupies(TaskState{Status: Ready, Reason: ReasonLaunching}) || Occupies(TaskState{Status: Ready}) {
		t.Error("Occupies must count launching tasks only")
	}
	tests := []struct {
		status Status
		silent time.Duration
		want   bool
	}{
		{Running, 10*time.Minute - time.Second, false},
		{Running, 10 * time.Minute, true},
		{Waiting, time.Hour, false},
		{Review, time.Hour, false},
		{Failed, time.Hour, false},
	}
	for _, tt := range tests {
		if got := IsStale(TaskState{Status: tt.status, LastEventAt: t0}, t0.Add(tt.silent), 10*time.Minute); got != tt.want {
			t.Errorf("IsStale(%s, %s) = %v", tt.status, tt.silent, got)
		}
	}
}

func TestWatch(t *testing.T) {
	type look struct {
		status Status
		reason string
	}
	running, idle, asks := look{Running, ""}, look{Waiting, ReasonTurnEnded}, look{Waiting, ReasonPermissionTerminal}
	for _, c := range []struct {
		from look
		on   Kind
		want look
	}{
		{look{}, SessionStarted, idle},
		{look{}, Ignored, idle},
		{running, SessionStarted, running}, // the conversation was compacted in the middle of a turn
		{idle, PromptSubmitted, running},
		{idle, ToolUsed, running},
		{asks, ToolUsed, running},
		{running, DoneReported, running},
		{running, PermissionRequested, asks},
		{running, TurnCompleted, idle},
		{asks, TurnCompleted, idle},
		{running, Ignored, running},
	} {
		if status, reason := Watch(c.from.status, c.from.reason, c.on); (look{status, reason}) != c.want {
			t.Errorf("%v on %s: got %s %s", c.from, c.on, status, reason)
		}
	}
}
