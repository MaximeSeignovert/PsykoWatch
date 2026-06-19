package checker

import (
	"context"
	"net/http"
	"time"

	"psykowatch/internal/domain"
)

type HTTPChecker struct {
	client *http.Client
}

func NewHTTPChecker(client *http.Client) *HTTPChecker {
	if client == nil {
		client = http.DefaultClient
	}
	return &HTTPChecker{client: client}
}

func (c *HTTPChecker) Check(ctx context.Context, rawURL string) domain.CheckResult {
	startedAt := time.Now()
	result := domain.CheckResult{URL: rawURL}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		result.Error = err.Error()
		result.LatencyMS = elapsedMS(startedAt)
		return result
	}

	resp, err := c.client.Do(req)
	if err != nil {
		result.Error = err.Error()
		result.LatencyMS = elapsedMS(startedAt)
		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode
	result.OK = resp.StatusCode >= http.StatusOK && resp.StatusCode < http.StatusBadRequest
	result.LatencyMS = elapsedMS(startedAt)
	return result
}

func elapsedMS(startedAt time.Time) int64 {
	elapsed := time.Since(startedAt).Milliseconds()
	if elapsed < 0 {
		return 0
	}
	return elapsed
}
