package app

import (
	"os/exec"

	"github.com/wailsapp/wails/v3/pkg/application"

	"kule/internal/engine"
	"kule/internal/i18n"
	"kule/internal/snapshot"
	"kule/internal/state"
)

// Service is the interface offered to the frontend. Every exported method is
// callable from frontend/src/backend.wails.ts by name.
type Service struct {
	engine  *engine.Engine
	windows *windows
}

func (s *Service) GetSnapshot() (snapshot.PlanSnapshot, error) { return s.engine.Snapshot() }

func (s *Service) Act(taskKey string, action string, permission int64) error {
	return s.engine.Act(taskKey, snapshot.ActionID(action), permission)
}

func (s *Service) GetTaskEvents(taskKey string, limit int) ([]snapshot.TaskEvent, error) {
	return s.engine.TaskEvents(taskKey, limit)
}

// GetTaskText returns what the viewer shows; kind is "diff" or "log".
func (s *Service) GetTaskText(taskKey, kind string) (string, error) {
	return s.engine.TaskText(taskKey, kind)
}

func (s *Service) SetMaxParallel(n int) error     { return s.engine.SetMaxParallel(n) }
func (s *Service) SetAutoAdvance(on bool) error   { return s.engine.SetAutoAdvance(on) }
func (s *Service) SetRunState(state string) error { return s.engine.SetRunState(state) }

// AddProject asks for a folder. Cancelling the dialog is not an error.
func (s *Service) AddProject() error {
	dir, err := application.Get().Dialog.OpenFile().
		CanChooseFiles(false).CanChooseDirectories(true).CanCreateDirectories(false).
		SetMessage(i18n.T("pick the git repository of the project")).SetButtonText(i18n.T("add")).
		PromptForSingleSelection()
	if err != nil || dir == "" {
		return err
	}
	return s.engine.AddProject(dir)
}

func (s *Service) CreatePlan() error { return s.engine.CreatePlan() }
func (s *Service) EditPlan() error   { return s.engine.EditPlan() }

// DraftPlan has a request split into tasks. While a proposal is on screen the
// text says what to change about it.
func (s *Service) DraftPlan(text string) error { return s.engine.DraftPlan(text) }

// AcceptDraft writes the proposal with this id into the plan.
func (s *Service) AcceptDraft(id int64, start bool) error { return s.engine.AcceptDraft(id, start) }
func (s *Service) DropDraft(id int64) error               { return s.engine.DropDraft(id) }

// The manager is a Codex conversation that directs the user's sessions.
func (s *Service) Conversations() ([]snapshot.Conversation, error) { return s.engine.Conversations() }
func (s *Service) ConnectManager(thread, name, brief, link string) error {
	return s.engine.ConnectManager(thread, name, brief, link)
}
func (s *Service) DisconnectManager() error      { return s.engine.DisconnectManager() }
func (s *Service) SetManagerAuto(on bool) error  { return s.engine.SetManagerAuto(on) }
func (s *Service) TellManager(text string) error { return s.engine.TellManager(text) }

// For a chat on chatgpt.com the user carries the question there and the answer back.
func (s *Service) ManagerQuestion() (string, error)    { return s.engine.ManagerQuestion() }
func (s *Service) OpenManagerChat() error              { return s.engine.OpenManagerChat() }
func (s *Service) TakeManagerAnswer(text string) error { return s.engine.TakeManagerAnswer(text) }

// The decisions of the open project, and the Excel file with its work.
func (s *Service) AddDecision(text string) error { return s.engine.AddDecision(text) }
func (s *Service) TakeBackDecision(id int64, back bool) error {
	return s.engine.TakeBackDecision(id, back)
}
func (s *Service) DecisionsFile() (string, error) { return s.engine.DecisionsFile() }
func (s *Service) UseWorkSheet(name string) error { return s.engine.UseWorkSheet(name) }
func (s *Service) DropWorkSheet() error           { return s.engine.DropWorkSheet() }
func (s *Service) OpenWorkSheet() error           { return s.engine.OpenWorkSheet() }

// AnswerRelay decides about a message of the manager: "send", "drop" or "taken".
func (s *Service) AnswerRelay(id int64, answer string) error { return s.engine.AnswerRelay(id, answer) }

func (s *Service) OpenProject(path string) error   { return s.engine.OpenProject(path) }
func (s *Service) RemoveProject(path string) error { return s.engine.RemoveProject(path) }

// TrustCommands approves the check commands the user was shown.
func (s *Service) TrustCommands(shown []string) error { return s.engine.TrustCommands(shown) }

// Progress decides about finished tasks: "ask", "keep" or "reset".
func (s *Service) Progress(choice string) error { return s.engine.Progress(choice) }

func (s *Service) ShelveSession(id int64, current bool) error {
	return s.engine.ShelveSession(id, current)
}

func (s *Service) NoteSession(id int64, note string) error { return s.engine.NoteSession(id, note) }

// AnswerSession answers a permission request of a session outside the plan.
func (s *Service) AnswerSession(permission int64, allow bool) error {
	return s.engine.AnswerSession(permission, allow)
}

// SetLanguage changes the language: "en" or "tr".
func (s *Service) SetLanguage(language string) error { return s.engine.SetLanguage(language) }

// SetApproval changes what runs without asking: "ask", "safe" or "all".
func (s *Service) SetApproval(mode string) error { return s.engine.SetApproval(mode) }

func (s *Service) GetSessionDetail(id int64) (state.SessionDetail, error) {
	return s.engine.SessionDetail(id)
}

func (s *Service) OpenSession(id int64) error { return s.engine.OpenSession(id) }

// InstallHooks connects an agent, UninstallHooks takes that back.
func (s *Service) InstallHooks(agent string) (snapshot.HookChange, error) {
	return s.engine.InstallHooks(agent)
}
func (s *Service) UninstallHooks(agent string) (snapshot.HookChange, error) {
	return s.engine.UninstallHooks(agent)
}

// LinkKulectl puts kulectl on the PATH of the user's terminal.
func (s *Service) LinkKulectl() (snapshot.KulectlLink, error) { return s.engine.LinkKulectl() }

// OpenNotificationSettings shows where the user lets kule notify.
func (s *Service) OpenNotificationSettings() error {
	if err := exec.Command("/usr/bin/open", notificationSettings).Run(); err != nil {
		return i18n.Err("the settings could not be opened: %w", err)
	}
	return nil
}

func (s *Service) TryNextPort() error { return s.engine.TryNextPort() }

// ShowMain opens the main window and, when taskKey is given, selects the task.
// action is one of the actions that show something there (diff, log).
func (s *Service) ShowMain(taskKey, action string) {
	s.windows.open(Selection{TaskKey: taskKey, Action: action})
}

// ShowSession opens the main window at a session outside the plan.
func (s *Service) ShowSession(id int64) { s.windows.open(Selection{Session: id}) }

// FitMenu is called by the menu bar window with its content height.
func (s *Service) FitMenu(height int) { s.windows.fitMenu(height) }

// surface puts the window on top because an agent waits for an answer. The
// keyboard stays where the user is typing.
func (s *Service) surface(r engine.Request) {
	s.showProject(r.Project)
	s.windows.raise(r.Held)
}

// reveal shows a task or a session in the main window, opening its project if needed.
func (s *Service) reveal(project, taskKey string, session int64) {
	s.showProject(project)
	s.windows.open(Selection{TaskKey: taskKey, Session: session})
}

func (s *Service) showProject(path string) {
	snap, err := s.engine.Snapshot()
	if err == nil && path != "" && snap.Project.Path != path {
		err = s.engine.OpenProject(path)
	}
	if err != nil {
		s.windows.app.Logger.Error("project not opened", "project", path, "error", err)
	}
}
