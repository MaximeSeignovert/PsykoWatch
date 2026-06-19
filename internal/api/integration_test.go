package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"psykowatch/internal/checker"
	"psykowatch/internal/domain"
	"psykowatch/internal/pool"
	"psykowatch/internal/store"
)

func TestPostThenGetBatchWithRealRunner(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	httpChecker := checker.NewHTTPChecker(target.Client())
	runner := pool.NewRunner(httpChecker)
	batchStore := store.NewMemoryStore()
	server := NewServer(runner, batchStore).Routes()

	body := bytes.NewBufferString(`{"urls":["` + target.URL + `"],"options":{"concurrency":1,"timeout_ms":1000}}`)
	postReq := httptest.NewRequest(http.MethodPost, "/v1/checks", body)
	postRec := httptest.NewRecorder()
	server.ServeHTTP(postRec, postReq)

	if postRec.Code != http.StatusCreated {
		t.Fatalf("POST status = %d, body = %s", postRec.Code, postRec.Body.String())
	}

	var created domain.Batch
	if err := json.NewDecoder(postRec.Body).Decode(&created); err != nil {
		t.Fatalf("decode POST: %v", err)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/v1/checks/"+created.ID, nil)
	getRec := httptest.NewRecorder()
	server.ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Fatalf("GET status = %d, body = %s", getRec.Code, getRec.Body.String())
	}

	var fetched domain.Batch
	if err := json.NewDecoder(getRec.Body).Decode(&fetched); err != nil {
		t.Fatalf("decode GET: %v", err)
	}
	if fetched.ID != created.ID || fetched.Summary.Up != 1 {
		t.Fatalf("lot relu incorrect: %+v", fetched)
	}
}

func TestStoreContextCancellationThroughAPI(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	req := httptest.NewRequest(http.MethodGet, "/v1/checks/b_test", nil).WithContext(ctx)
	rec := httptest.NewRecorder()
	NewServer(stubRunner{}, store.NewMemoryStore()).Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
}
