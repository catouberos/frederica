package tasks

import "github.com/go-co-op/gocron/v2"

type Task interface {
	Name() string
	Schedule(gocron.Scheduler) error
}
