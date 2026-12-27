//go:build server

package app

import (
	"log/slog"

	"kule/internal/engine"
)

// notifier only logs: a browser build has no system notifications.
type notifier struct {
	log     *slog.Logger
	wanted  func() bool
	status  func(string)
	clicked func(project, taskKey string, session int64)
}

func (n *notifier) enqueue(notice engine.Notice) {
	n.log.Info("notification", "title", notice.Title, "body", notice.Body)
}
