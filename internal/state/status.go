package state

// Status is the lifecycle position of a task.
type Status string

const (
	Blocked   Status = "blocked"
	Ready     Status = "ready"
	Queued    Status = "queued"
	Running   Status = "running"
	Waiting   Status = "waiting"
	Review    Status = "review"
	Verifying Status = "verifying"
	Done      Status = "done"
	Failed    Status = "failed"
)

// Statuses lists every status in display order.
var Statuses = []Status{Blocked, Ready, Queued, Running, Waiting, Verifying, Review, Failed, Done}
