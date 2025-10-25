package storage

import (
	"context"
	"sync"

	"github.com/dicedb/dice/internal/app"
	"github.com/dicedb/dice/internal/domain"
)

type memoryKV struct {
	mu sync.RWMutex
	m  map[string]domain.Value
}

func NewMemoryKV() app.KVStore {
	return &memoryKV{m: make(map[string]domain.Value)}
}

func (s *memoryKV) Get(ctx context.Context, key string) (domain.Value, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.m[key]
	return v, ok, nil
}

func (s *memoryKV) Set(ctx context.Context, key string, val domain.Value) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key] = val
	return nil
}
