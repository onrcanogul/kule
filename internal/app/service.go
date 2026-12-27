package app

import (
	"github.com/wailsapp/wails/v3/pkg/application"

	"kule/internal/engine"
	"kule/internal/snapshot"
)

// Service is the interface offered to the frontend. Every exported method is
// callable from frontend/src/backend.wails.ts by name.
type Service struct {
	engine *engine.Engine
}

func (s *Service) GetSnapshot() (snapshot.PlanSnapshot, error) { return s.engine.Snapshot() }

func (s *Service) Act(taskKey string, action string) error {
	return s.engine.Act(taskKey, snapshot.ActionID(action))
}

func (s *Service) GetTaskEvents(taskKey string, limit int) ([]snapshot.TaskEvent, error) {
	return s.engine.TaskEvents(taskKey, limit)
}

func (s *Service) SetMaxParallel(n int) error     { return s.engine.SetMaxParallel(n) }
func (s *Service) SetAutoAdvance(on bool) error   { return s.engine.SetAutoAdvance(on) }
func (s *Service) SetRunState(state string) error { return s.engine.SetRunState(state) }

// AddProject asks for a folder. Cancelling the dialog is not an error.
func (s *Service) AddProject() error {
	dir, err := application.Get().Dialog.OpenFile().
		CanChooseFiles(false).CanChooseDirectories(true).CanCreateDirectories(false).
		SetMessage("projenin git deposunu seç").SetButtonText("ekle").
		PromptForSingleSelection()
	if err != nil || dir == "" {
		return err
	}
	return s.engine.AddProject(dir)
}

func (s *Service) OpenProject(path string) error   { return s.engine.OpenProject(path) }
func (s *Service) RemoveProject(path string) error { return s.engine.RemoveProject(path) }

func (s *Service) BindSession(id int64, taskKey string) error {
	return s.engine.BindSession(id, taskKey)
}
func (s *Service) TryNextPort() error { return s.engine.TryNextPort() }
