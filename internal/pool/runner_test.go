package pool

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"psykowatch/internal/domain"
)

type mockChecker struct {
	delay     time.Duration
	maxActive int32
	active    int32
	calls     int32
}

func (m *mockChecker) Check(ctx context.Context, rawURL string) domain.CheckResult {
	active := atomic.AddInt32(&m.active, 1)
	defer atomic.AddInt32(&m.active, -1)
	atomic.AddInt32(&m.calls, 1)

	for {
		currentMax := atomic.LoadInt32(&m.maxActive)
		if active <= currentMax || atomic.CompareAndSwapInt32(&m.maxActive, currentMax, active) {
			break
		}
	}

	select {
	case <-ctx.Done():
		return domain.CheckResult{URL: rawURL, OK: false, Error: ctx.Err().Error()}
	case <-time.After(m.delay):
		return domain.CheckResult{URL: rawURL, StatusCode: 200, OK: true, LatencyMS: m.delay.Milliseconds()}
	}
}

func TestRunnerRespectsConcurrencyLimit(t *testing.T) {
	checker := &mockChecker{delay: 20 * time.Millisecond}
	runner := NewRunner(checker)
	urls := []string{
		"https://example.com/1",
		"https://example.com/2",
		"https://example.com/3",
		"https://example.com/4",
		"https://example.com/5",
	}

	batch, err := runner.Run(context.Background(), urls, domain.Options{Concurrency: 2, TimeoutMS: 500})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(batch.Results) != len(urls) {
		t.Fatalf("resultats = %d, attendu %d", len(batch.Results), len(urls))
	}
	if got := atomic.LoadInt32(&checker.maxActive); got > 2 {
		t.Fatalf("concurrence max = %d, attendu <= 2", got)
	}
}

func TestRunnerCancelsOnContextTimeout(t *testing.T) {
	checker := &mockChecker{delay: 200 * time.Millisecond}
	runner := NewRunner(checker)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	_, err := runner.Run(ctx, []string{
		"https://example.com/1",
		"https://example.com/2",
		"https://example.com/3",
	}, domain.Options{Concurrency: 1, TimeoutMS: 500})
	if err == nil {
		t.Fatal("erreur de timeout attendue")
	}
}

func TestRunnerDoesNotDeadlock(t *testing.T) {
	checker := &mockChecker{delay: time.Millisecond}
	runner := NewRunner(checker)

	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = runner.Run(context.Background(), makeTestURLs(50), domain.Options{Concurrency: 8, TimeoutMS: 1000})
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("deadlock probable")
	}
}

func TestRunnerCanRunInParallel(t *testing.T) {
	checker := &mockChecker{delay: time.Millisecond}
	runner := NewRunner(checker)

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := runner.Run(context.Background(), makeTestURLs(10), domain.Options{Concurrency: 3, TimeoutMS: 1000})
			if err != nil {
				t.Errorf("run: %v", err)
			}
		}()
	}
	wg.Wait()
}

func makeTestURLs(n int) []string {
	urls := make([]string, n)
	for i := range urls {
		urls[i] = "https://example.com"
	}
	return urls
}
