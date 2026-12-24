package backup

import (
	"context"
	"log"
	"time"
)

type Scheduler struct {
	interval time.Duration
	runOnce  func(ctx context.Context)
}

func NewScheduler(interval time.Duration, runOnce func(ctx context.Context)) *Scheduler {
	return &Scheduler{interval: interval, runOnce: runOnce}
}

func (s *Scheduler) Start(ctx context.Context) {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			log.Println("backup scheduler: running scheduled backups")
			s.runOnce(ctx)
		}
	}
}
