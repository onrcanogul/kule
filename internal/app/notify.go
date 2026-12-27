//go:build !server

package app

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"

	"kule/internal/engine"
)

// notifier turns engine notices into system notifications. When the system
// has none to offer, or the user said no, it stays quiet.
type notifier struct {
	log     *slog.Logger
	wanted  func() bool                                  // false when the user turned them off in config.yaml
	status  func(string)                                 // reports what the system allows
	clicked func(project, taskKey string, session int64) // the user opened a notification

	native *notifications.NotificationService
	queue  chan engine.Notice
	stop   context.CancelFunc
	last   string // the status passed on last
	once   sync.Once
}

func (n *notifier) init() {
	n.once.Do(func() { n.queue = make(chan engine.Notice, 32) })
}

// enqueue never blocks the engine.
func (n *notifier) enqueue(notice engine.Notice) {
	n.init()
	select {
	case n.queue <- notice:
	default:
		n.log.Warn("notification dropped", "task", notice.TaskKey)
	}
}

func (n *notifier) ServiceName() string { return "kule/notifier" }

// ServiceStartup is called by Wails. An app without a bundle identifier (go
// run) cannot notify; that must not keep it from starting.
func (n *notifier) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	n.init()
	native := notifications.New()
	if err := native.ServiceStartup(ctx, options); err != nil {
		n.log.Warn("no system notifications", "error", err)
		return nil
	}
	n.native = native
	native.OnNotificationResponse(func(result notifications.NotificationResult) {
		if result.Error != nil {
			n.log.Warn("notification response", "error", result.Error)
			return
		}
		project, _ := result.Response.UserInfo["project"].(string)
		task, _ := result.Response.UserInfo["task"].(string)
		text, _ := result.Response.UserInfo["session"].(string)
		session, _ := strconv.ParseInt(text, 10, 64) // empty for a task
		n.clicked(project, task, session)
	})
	ctx, n.stop = context.WithCancel(ctx)
	go n.run(ctx)
	return nil
}

func (n *notifier) ServiceShutdown() error {
	if n.native == nil {
		return nil
	}
	n.stop()
	return n.native.ServiceShutdown()
}

// permissionStep is how often a missing permission is looked at again: it is
// given in the system settings, and nothing reports that.
const permissionStep = 5 * time.Second

func (n *notifier) run(ctx context.Context) {
	if !n.wanted() {
		n.status("off")
		return
	}
	if !n.allowed() {
		// macOS asks the user once. After that this only returns the answer.
		if _, err := n.native.RequestNotificationAuthorization(); err != nil {
			n.log.Warn("notification permission", "error", err)
		}
		n.allowed()
	}
	tick := time.NewTicker(permissionStep)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if n.last != "granted" {
				n.allowed()
			}
		case notice := <-n.queue:
			if err := n.send(notice); err != nil {
				n.log.Warn("notification not sent", "task", notice.TaskKey, "error", err)
			}
		}
	}
}

// allowed asks the system and passes a changed answer on.
func (n *notifier) allowed() bool {
	ok, err := n.native.CheckNotificationAuthorization()
	if err != nil {
		n.log.Warn("notification permission", "error", err)
		return false
	}
	status := "denied"
	if ok {
		status = "granted"
	}
	if status != n.last {
		n.last = status
		n.status(status)
	}
	return ok
}

// send shows a notification with the system's own sound, which follows the
// user's focus and sound settings.
func (n *notifier) send(notice engine.Notice) error {
	if !n.allowed() {
		return nil
	}
	id, data := fmt.Sprintf("task-%d", notice.TaskID), map[string]any{"project": notice.Project, "task": notice.TaskKey}
	if notice.Session != 0 {
		id = fmt.Sprintf("session-%d", notice.Session)
		data["session"] = strconv.FormatInt(notice.Session, 10)
	}
	return n.native.SendNotification(notifications.NotificationOptions{
		ID:       id, // replaces the older one about the same work
		Title:    notice.Title,
		Body:     notice.Body,
		ThreadID: notice.Project,
		Data:     data,
	})
}
