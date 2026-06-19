package pool

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"

	"psykowatch/internal/domain"
)

type Runner struct {
	checker domain.Checker
	now     func() time.Time
}

func NewRunner(checker domain.Checker) *Runner {
	return &Runner{
		checker: checker,
		now:     time.Now,
	}
}

func (r *Runner) Run(ctx context.Context, urls []string, opts domain.Options) (domain.Batch, error) {
	startedAt := r.now()
	batchCtx, cancel := context.WithTimeout(ctx, batchTimeout(len(urls), opts))
	defer cancel()

	jobs := make(chan string)
	results := make(chan domain.CheckResult, len(urls))

	var wg sync.WaitGroup
	workerCount := opts.Concurrency
	if len(urls) < workerCount {
		workerCount = len(urls)
	}

	for i := 0; i < workerCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r.worker(batchCtx, jobs, results, opts.TimeoutMS)
		}()
	}

	go func() {
		defer close(jobs)
		for _, rawURL := range urls {
			select {
			case <-batchCtx.Done():
				return
			case jobs <- rawURL:
			}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	collected := make([]domain.CheckResult, 0, len(urls))
	for result := range results {
		collected = append(collected, result)
	}

	batch := domain.Batch{
		ID:        newBatchID(),
		CreatedAt: startedAt.UTC(),
		Results:   collected,
		Summary:   domain.AggregateSummary(collected, startedAt),
	}

	if err := batchCtx.Err(); err != nil && len(collected) < len(urls) {
		return batch, err
	}
	return batch, nil
}

func (r *Runner) worker(ctx context.Context, jobs <-chan string, results chan<- domain.CheckResult, timeoutMS int) {
	for rawURL := range jobs {
		urlCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutMS)*time.Millisecond)
		result := r.checker.Check(urlCtx, rawURL)
		cancel()

		select {
		case <-ctx.Done():
			return
		case results <- result:
		}
	}
}

func batchTimeout(urlCount int, opts domain.Options) time.Duration {
	if urlCount <= 0 {
		return time.Duration(opts.TimeoutMS) * time.Millisecond
	}
	waves := urlCount / opts.Concurrency
	if urlCount%opts.Concurrency != 0 {
		waves++
	}
	return time.Duration(waves*opts.TimeoutMS) * time.Millisecond
}

func newBatchID() string {
	var buf [3]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "b_" + hex.EncodeToString([]byte(time.Now().Format("150405.000000000")))
	}
	return "b_" + hex.EncodeToString(buf[:])
}
