package store

import (
	"context"
	"fmt"
	"sync"

	"psykowatch/internal/domain"
)

type MemoryStore struct {
	mu      sync.RWMutex
	batches map[string]domain.Batch
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		batches: make(map[string]domain.Batch),
	}
}

func (s *MemoryStore) Save(ctx context.Context, batch domain.Batch) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.batches[batch.ID] = cloneBatch(batch)
	return nil
}

func (s *MemoryStore) Get(ctx context.Context, id string) (domain.Batch, error) {
	if err := ctx.Err(); err != nil {
		return domain.Batch{}, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	batch, ok := s.batches[id]
	if !ok {
		return domain.Batch{}, fmt.Errorf("lecture du lot %s: %w", id, domain.ErrBatchNotFound)
	}

	return cloneBatch(batch), nil
}

func cloneBatch(batch domain.Batch) domain.Batch {
	if batch.Results == nil {
		return batch
	}
	batch.Results = append([]domain.CheckResult(nil), batch.Results...)
	return batch
}
