package events

import "go.laravel.com/broadcast"

type TasksUpdated struct {
	Reason string `json:"reason"`
}

func (TasksUpdated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Public("demo.tasks")}
}

type LabUpdated struct {
	Reason string `json:"reason"`
}

func (LabUpdated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Public("demo.lab")}
}

type ActivityRecorded struct {
	Category string
	Title    string
	Detail   string
}
