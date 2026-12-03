package medialibrary

import (
	"context"
	"errors"
	"reflect"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/queue"
)

// JobFactory registers the chosen serialized type and builds that same type at dispatch.
// Make must return the type of Prototype and the job must implement Handle(context.Context) error.
type JobFactory struct {
	Prototype any
	Make      func(JobPayload) any
}

type JobPayload struct {
	MediaID     int64    `json:"media_id"`
	Names       []string `json:"names"`
	OnlyMissing bool     `json:"only_missing"`
	Connection  string   `json:"connection"`
}

type PerformConversions struct{ JobPayload }

func (PerformConversions) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{5 * time.Second}}
}
func (j PerformConversions) Handle(ctx context.Context) error {
	err := From(ctx).OnConnection(j.Connection).PerformConversions(ctx, j.MediaID, j.Names, j.OnlyMissing)
	if db.IsNotFound(err) {
		return nil
	}
	return err
}

type GenerateResponsiveImages struct{ JobPayload }

func (GenerateResponsiveImages) JobOptions() queue.Options {
	return queue.Options{Tries: 3, Backoff: []time.Duration{5 * time.Second}}
}
func (j GenerateResponsiveImages) Handle(ctx context.Context) error {
	names := j.Names
	if len(names) == 0 {
		names = []string{""}
	}
	for _, name := range names {
		err := From(ctx).OnConnection(j.Connection).GenerateResponsive(ctx, j.MediaID, name)
		if db.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (l *Library) dispatch(ctx context.Context, id int64, names []string, missing, queued, responsive bool) error {
	factory := l.config.ConversionJob
	if responsive {
		factory = l.config.ResponsiveJob
	}
	job := factory.Make(JobPayload{MediaID: id, Names: names, OnlyMissing: missing, Connection: l.connection})
	if reflect.TypeOf(job) != reflect.TypeOf(factory.Prototype) {
		return errors.New("medialibrary: job factory returned a type different from its registered prototype")
	}
	if !queued {
		return queue.DispatchSync(ctx, job)
	}
	pending := queue.OnConnection(l.config.QueueConnection)
	if l.config.QueueName != "" {
		pending = pending.OnQueue(l.config.QueueName)
	}
	_, err := pending.Dispatch(ctx, job)
	return err
}
