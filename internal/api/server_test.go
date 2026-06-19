package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"psykowatch/internal/domain"
	"psykowatch/internal/store"
)

type stubRunner struct{}

func (r stubRunner) Run(ctx context.Context, urls []string, opts domain.Options) (domain.Batch, error) {
	results := make([]domain.CheckResult, 0, len(urls))
	for _, rawURL := range urls {
		results = append(results, domain.CheckResult{URL: rawURL, StatusCode: http.StatusOK, OK: true, LatencyMS: 1})
	}
	return domain.Batch{
		ID:        "b_test",
		CreatedAt: time.Date(2026, 6, 18, 10, 0, 0, 0, time.UTC),
		Results:   results,
		Summary:   domain.Summary{Total: len(results), Up: len(results), DurationMS: 1},
	}, nil
}

func TestPostChecksSuccess(t *testing.T) {
	server := NewServer(stubRunner{}, store.NewMemoryStore()).Routes()
	body := bytes.NewBufferString(`{"urls":["https://go.dev"],"options":{"concurrency":4,"timeout_ms":2000}}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/checks", body)
	rec := httptest.NewRecorder()

	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}

	var batch domain.Batch
	if err := json.NewDecoder(rec.Body).Decode(&batch); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if batch.ID != "b_test" || batch.Summary.Total != 1 || len(batch.Results) != 1 {
		t.Fatalf("reponse incorrecte: %+v", batch)
	}
}

func TestGetUnknownBatchReturns404(t *testing.T) {
	server := NewServer(stubRunner{}, store.NewMemoryStore()).Routes()
	req := httptest.NewRequest(http.MethodGet, "/v1/checks/b_missing", nil)
	rec := httptest.NewRecorder()

	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	assertErrorCode(t, rec, "batch_not_found")
}

func TestPostChecksValidationReturns400(t *testing.T) {
	server := NewServer(stubRunner{}, store.NewMemoryStore()).Routes()
	req := httptest.NewRequest(http.MethodPost, "/v1/checks", bytes.NewBufferString(`{"urls":["ftp://example.com"]}`))
	rec := httptest.NewRecorder()

	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
	assertErrorCode(t, rec, "invalid_request")
}

func assertErrorCode(t *testing.T, rec *httptest.ResponseRecorder, want string) {
	t.Helper()

	var response errorResponse
	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if response.Error.Code != want {
		t.Fatalf("code = %s, attendu %s", response.Error.Code, want)
	}
}
