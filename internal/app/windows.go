package app

import (
	_ "embed"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"kule/internal/i18n"
	"kule/internal/snapshot"
	"kule/internal/store"
)

//go:embed tray.png
var trayIcon []byte

const (
	eventSelect = "task:selected"

	menuWidth     = 380
	menuMinHeight = 160
	menuMaxHeight = 800
	menuGap       = 6

	raisedFor = 10 * time.Second
)

// Selection asks the main window to select a task or a session and, optionally, to run an
// action that shows something there.
type Selection struct {
	TaskKey string `json:"taskKey"`
	Action  string `json:"action,omitempty"`
	Session int64  `json:"session,omitempty"` // set instead of TaskKey
}

func init() {
	application.RegisterEvent[Selection](eventSelect)
}

// windows holds the two windows and the menu bar item.
type windows struct {
	app      *application.App
	main     *application.WebviewWindow
	menu     *application.WebviewWindow
	tray     *application.SystemTray
	labels   chan string
	raised   atomic.Bool // the main window stays above the others
	language string      // of the menu bar menu; only update changes it
	asking   atomic.Bool // the last snapshot had an open request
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
	w.main.OnWindowEvent(events.Common.WindowLostFocus, func(*application.WindowEvent) { w.lower() })
	// Wails would bring back every hidden window, the menu bar one included.
	app.Event.RegisterApplicationEventHook(events.Mac.ApplicationShouldHandleReopen, func(e *application.ApplicationEvent) {
		e.Cancel()
		w.showMain()
	})

	w.tray = app.SystemTray.New()
	w.language = i18n.Current()
	w.tray.SetTemplateIcon(trayIcon).SetMenu(w.trayMenu()).AttachWindow(w.menu).WindowOffset(menuGap)
	go func() { // SetLabel waits for the main thread, which must not hold up the engine
		for label := range w.labels {
			w.tray.SetLabel(label)
		}
	}()
	return w
}

func (w *windows) trayMenu() *application.Menu {
	menu := w.app.NewMenu()
	menu.Add(i18n.T("open window")).OnClick(func(*application.Context) { w.showMain() })
	menu.AddSeparator()
	menu.Add(i18n.T("quit kule")).OnClick(func(*application.Context) { w.app.Quit() })
	return menu
}

// update shows how much waits for the user next to the icon, and lets go of
// the top once no request is open.
func (w *windows) update(s snapshot.PlanSnapshot) {
	label, n, open := "", len(s.Attention), false
	for _, x := range s.Unmatched {
		if x.NeedsUser() {
			n++
		}
		open = open || x.Request != nil
	}
	if s.Manager != nil {
		if s.Manager.Web && s.Manager.Unasked > 0 {
			n++
		}
		for _, r := range s.Manager.Relays {
			if r.Status == store.RelayProposed {
				n++
			}
		}
	}
	for _, phase := range s.Phases {
		for _, t := range phase.Tasks {
			open = open || t.Attention != nil && t.Attention.PermissionID != 0
		}
	}
	if open {
		w.asking.Store(true)
	} else if w.asking.Swap(false) {
		w.lower()
	}
	if n > 0 {
		label = fmt.Sprintf(" %d", n)
	}
	if w.language != s.Language {
		w.language = s.Language
		go w.tray.SetMenu(w.trayMenu()) // waits for the main thread
	}
	select {
	case <-w.labels: // replace a label that was never shown
	default:
	}
	w.labels <- label
}

// raise shows the main window above every other one without taking the
// keyboard, so an enter meant for another app cannot answer a request. It
// stays there until the request is settled, or for a moment when only the
// agent's own window can answer.
func (w *windows) raise(held bool) {
	w.main.UnMinimise()
	if !w.main.IsFocused() {
		w.main.Hide() // coming back moves it to the desktop the user is on
	}
	w.main.SetAlwaysOnTop(true)
	w.main.Show()
	w.raised.Store(true)
	if !held {
		time.AfterFunc(raisedFor, w.lower)
	}
}

// lower makes it an ordinary window again.
func (w *windows) lower() {
	if w.raised.CompareAndSwap(true, false) {
		go w.main.SetAlwaysOnTop(false) // waits for the main thread
	}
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
	if sel.TaskKey != "" || sel.Session != 0 {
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
