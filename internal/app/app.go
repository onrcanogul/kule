package app

import (
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"

	"kule/internal/config"
	"kule/internal/engine"
	"kule/internal/snapshot"
)

const eventSnapshot = "snapshot:changed"

func init() {
	application.RegisterEvent[snapshot.PlanSnapshot](eventSnapshot)
}

// Run opens the desktop application and blocks until it quits.
func Run(assets fs.FS) error {
	paths, err := config.Locate()
	if err != nil {
		return err
	}
	if err := paths.Ensure(); err != nil {
		return err
	}
	logFile, err := os.OpenFile(filepath.Join(paths.Logs(), "kule.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer logFile.Close()
	log := slog.New(slog.NewTextHandler(logFile, nil))

	notify := &notifier{log: log}
	eng, err := engine.New(engine.Options{Paths: paths, Log: log, Notify: notify.enqueue})
	if err != nil {
		return err
	}

	service := &Service{engine: eng}
	app := application.New(application.Options{
		Name:        "kule",
		Description: "coding agent control tower",
		Logger:      log,
		Services:    []application.Service{application.NewService(service), application.NewService(notify)},
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
	})
	service.windows = newWindows(app)
	notify.status = eng.SetNotifications
	notify.clicked = service.reveal
	eng.Start(func(s snapshot.PlanSnapshot) {
		app.Event.Emit(eventSnapshot, s)
		service.windows.update(s)
	})
	return errors.Join(app.Run(), eng.Close())
}
