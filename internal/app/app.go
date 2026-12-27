package app

import (
	"io/fs"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Run opens the desktop application and blocks until it quits.
func Run(assets fs.FS) error {
	app := application.New(application.Options{
		Name:        "kule",
		Description: "coding agent control tower",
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
	return app.Run()
}
