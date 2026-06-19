package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"psykowatch/internal/domain"
)

func TestMemoryStoreSaveAndGet(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	batch := domain.Batch{
		ID:        "b_test",
		CreatedAt: time.Now().UTC(),
		Results: []domain.CheckResult{
			{URL: "https://go.dev", StatusCode: 200, OK: true, LatencyMS: 12},
		},
		Summary: domain.Summary{Total: 1, Up: 1},
	}

	if err := store.Save(ctx, batch); err != nil {
		t.Fatalf("save: %v", err)
	}

	got, err := store.Get(ctx, "b_test")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.ID != batch.ID || len(got.Results) != 1 || got.Results[0].URL != batch.Results[0].URL {
		t.Fatalf("lot incorrect: %+v", got)
	}

	got.Results[0].URL = "https://modified.example"
	again, err := store.Get(ctx, "b_test")
	if err != nil {
		t.Fatalf("get second: %v", err)
	}
	if again.Results[0].URL != batch.Results[0].URL {
		t.Fatalf("le store expose une reference mutable: %+v", again.Results[0])
	}
}

func TestMemoryStoreGetUnknownWrapsErrBatchNotFound(t *testing.T) {
	store := NewMemoryStore()

	_, err := store.Get(context.Background(), "b_missing")
	if !errors.Is(err, domain.ErrBatchNotFound) {
		t.Fatalf("ErrBatchNotFound attendu, obtenu %v", err)
	}
}
