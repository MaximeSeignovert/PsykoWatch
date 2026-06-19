package domain

import (
	"context"
	"errors"
	"fmt"
	"time"
)

var ErrBatchNotFound = errors.New("batch not found")

type ValidationError struct {
	Field   string
	Message string
}

func (e ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

type CheckResult struct {
	URL        string `json:"url"`
	StatusCode int    `json:"status_code,omitempty"`
	OK         bool   `json:"ok"`
	LatencyMS  int64  `json:"latency_ms"`
	Error      string `json:"error,omitempty"`
}

type Summary struct {
	Total      int   `json:"total"`
	Up         int   `json:"up"`
	Down       int   `json:"down"`
	DurationMS int64 `json:"duration_ms"`
}

type Batch struct {
	ID        string        `json:"batch_id"`
	CreatedAt time.Time     `json:"created_at"`
	Summary   Summary       `json:"summary"`
	Results   []CheckResult `json:"results"`
}

type Options struct {
	Concurrency int `json:"concurrency,omitempty"`
	TimeoutMS   int `json:"timeout_ms,omitempty"`
}

type Checker interface {
	Check(ctx context.Context, url string) CheckResult
}

type Store interface {
	Save(ctx context.Context, b Batch) error
	Get(ctx context.Context, id string) (Batch, error)
}
