package app

import (
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"kule/internal/config"
	"kule/internal/engine"
	"kule/internal/i18n"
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

	if err := installKulectl(paths); err != nil {
		log.Error("kulectl not installed", "error", err)
	}

	notify := &notifier{log: log}
	service := &Service{}
	eng, err := engine.New(engine.Options{
		Paths: paths, Log: log, Language: i18n.System(), Notify: notify.enqueue, OpenFile: openFile,
		Surface: func(r engine.Request) { go service.surface(r) }, // the agent's request must not wait for the window
	})
	if err != nil {
		return err
	}

	service.engine = eng
	app := application.New(application.Options{
		Name:        "kule",
		Description: "coding agent control tower",
		Logger:      log,
		Services:    []application.Service{application.NewService(service), application.NewService(notify)},
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
	})
	service.windows = newWindows(app)
	notify.wanted, notify.status = eng.WantsNotifications, eng.SetNotifications
	notify.clicked = service.reveal
	eng.Start(func(s snapshot.PlanSnapshot) {
		app.Event.Emit(eventSnapshot, s)
		service.windows.update(s)
	})
	return errors.Join(app.Run(), eng.Close())
}

// installKulectl copies the kulectl shipped next to this program to
// ~/.kule/bin, so hooks and sessions survive a moved, updated or deleted app.
func installKulectl(paths config.Paths) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return err
	}
	return config.InstallKulectl(paths, filepath.Join(filepath.Dir(exe), "kulectl"))
}

// notificationSettings is the page of kule in the system settings.
const notificationSettings = "x-apple.systempreferences:com.apple.Notifications-Settings.extension?id=app.kule.desktop"

// openFile shows a file in the user's editor: the app registered for its type,
// or else the default text editor.
func openFile(path string) error {
	if exec.Command("/usr/bin/open", path).Run() == nil {
		return nil
	}
	if out, err := exec.Command("/usr/bin/open", "-t", path).CombinedOutput(); err != nil {
		return i18n.Err("the file could not be opened: %s", strings.TrimSpace(string(out)))
	}
	return nil
}
