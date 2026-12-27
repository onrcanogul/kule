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

	eng, err := engine.New(engine.Options{Paths: paths, Log: log})
	if err != nil {
		return err
	}

	app := application.New(application.Options{
		Name:        "kule",
		Description: "coding agent control tower",
		Logger:      log,
		Services:    []application.Service{application.NewService(&Service{engine: eng})},
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Mac:         application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "main",
		Title:            "kule",
		Width:            1360,
		Height:           1020,
		MinWidth:         720,
		MinHeight:        560,
		BackgroundColour: application.NewRGB(0x1C, 0x1B, 0x22),
		Mac: application.MacWindow{
			TitleBar:   application.MacTitleBar{AppearsTransparent: true},
			Appearance: application.NSAppearanceNameDarkAqua,
		},
		URL: "/",
	})
	eng.Start(func(s snapshot.PlanSnapshot) { app.Event.Emit(eventSnapshot, s) })
	return errors.Join(app.Run(), eng.Close())
}
