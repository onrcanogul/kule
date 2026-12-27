package app

import (
	_ "embed"
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"kule/internal/snapshot"
)

//go:embed tray.png
var trayIcon []byte

const (
	eventSelect = "task:selected"

	menuWidth     = 380
	menuMinHeight = 160
	menuMaxHeight = 800
	menuGap       = 6
)

// Selection asks the main window to select a task and, optionally, to run an
// action that shows something there.
type Selection struct {
	TaskKey string `json:"taskKey"`
	Action  string `json:"action,omitempty"`
}

func init() {
	application.RegisterEvent[Selection](eventSelect)
}

// windows holds the two windows and the menu bar item.
type windows struct {
	app    *application.App
	main   *application.WebviewWindow
	menu   *application.WebviewWindow
	tray   *application.SystemTray
	labels chan string
}

func newWindows(app *application.App) *windows {
	w := &windows{app: app, labels: make(chan string, 1)}
	background := application.NewRGB(0x1C, 0x1B, 0x22)
	w.main = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "main",
		Title:            "kule",
		Width:            1360,
		Height:           1020,
		MinWidth:         720,
		MinHeight:        560,
		BackgroundColour: background,
		Mac: application.MacWindow{
			TitleBar:   application.MacTitleBar{AppearsTransparent: true},
			Appearance: application.NSAppearanceNameDarkAqua,
		},
		URL: "/",
	})
	w.menu = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             "menubar",
		Title:            "kule",
		Width:            menuWidth,
		Height:           menuMinHeight,
		Frameless:        true,
		AlwaysOnTop:      true,
		Hidden:           true,
		DisableResize:    true,
		HideOnEscape:     true,
		HideOnFocusLost:  true,
		BackgroundColour: background,
		Mac: application.MacWindow{
			Appearance:   application.NSAppearanceNameDarkAqua,
			CornerRadius: 16,
		},
		URL: "/#/menubar",
	})
	// Closing a window hides it: kule lives on in the menu bar.
	for _, window := range []*application.WebviewWindow{w.main, w.menu} {
		window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
			window.Hide()
			e.Cancel()
		})
	}
	// Wails would bring back every hidden window, the menu bar one included.
	app.Event.RegisterApplicationEventHook(events.Mac.ApplicationShouldHandleReopen, func(e *application.ApplicationEvent) {
		e.Cancel()
		w.showMain()
	})

	menu := app.NewMenu()
	menu.Add("pencereyi aç").OnClick(func(*application.Context) { w.showMain() })
	menu.AddSeparator()
	menu.Add("kule'den çık").OnClick(func(*application.Context) { app.Quit() })
	w.tray = app.SystemTray.New()
	w.tray.SetTemplateIcon(trayIcon).SetMenu(menu).AttachWindow(w.menu).WindowOffset(menuGap)
	go func() { // SetLabel waits for the main thread, which must not hold up the engine
		for label := range w.labels {
			w.tray.SetLabel(label)
		}
	}()
	return w
}

// update shows how many tasks wait for the user next to the icon.
func (w *windows) update(s snapshot.PlanSnapshot) {
	label := ""
	if n := len(s.Attention); n > 0 {
		label = fmt.Sprintf(" %d", n)
	}
	select {
	case <-w.labels: // replace a label that was never shown
	default:
	}
	w.labels <- label
}

func (w *windows) showMain() {
	w.main.Show()
	w.main.Restore()
	w.main.Focus()
}

// open brings the main window forward with a task selected.
func (w *windows) open(sel Selection) {
	w.menu.Hide()
	w.showMain()
	if sel.TaskKey != "" {
		w.app.Event.Emit(eventSelect, sel)
	}
}

// fitMenu gives the menu bar window the height of its content.
func (w *windows) fitMenu(height int) {
	height = min(max(height, menuMinHeight), menuMaxHeight)
	if w.menu.Height() == height {
		return
	}
	w.menu.SetSize(menuWidth, height)
	if w.menu.IsVisible() { // resizing keeps the bottom edge, the top must stay
		if err := w.tray.PositionWindow(w.menu, menuGap); err != nil {
			w.app.Logger.Warn("menu bar window not positioned", "error", err)
		}
	}
}
