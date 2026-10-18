package worker

import (
	"context"
	"log"
	"sync"
	"time"
)

// Job is one scheduled task. Run does the work and reports how many items it
// handled; a non-nil error may still come with a partial count.
type Job struct {
	Name    string
	Every   time.Duration
	Timeout time.Duration
	Run     func(ctx context.Context) (int, error)
}

// Run starts every job and blocks until ctx is cancelled and every in-flight
// run has finished. Each job runs once immediately, then every Every. A job
// never overlaps itself: ticks that fire while a run is still going are
// dropped, not queued.
func Run(ctx context.Context, jobs []Job) {
	var wg sync.WaitGroup
	for _, job := range jobs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			loop(ctx, job)
		}()
	}
	wg.Wait()
}

func loop(ctx context.Context, job Job) {
	ticker := time.NewTicker(job.Every)
	defer ticker.Stop()

	for {
		runOnce(ctx, job)

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func runOnce(ctx context.Context, job Job) {
	ctx, cancel := context.WithTimeout(ctx, job.Timeout)
	defer cancel()

	n, err := job.Run(ctx)
	if err != nil {
		log.Printf("job %s: handled %d, failed: %v", job.Name, n, err)
		return
	}
	if n > 0 {
		log.Printf("job %s: handled %d", job.Name, n)
	}
}
