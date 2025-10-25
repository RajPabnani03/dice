package app

import (
	"context"

	"github.com/dicedb/dice/internal/domain"
)

type commandService struct {
	kv KVStore
}

func NewCommandService(kv KVStore) CommandService {
	return &commandService{kv: kv}
}

func (s *commandService) Set(ctx context.Context, key string, val []byte) error {
	return s.kv.Set(ctx, key, domain.Value{Data: val})
}

func (s *commandService) Get(ctx context.Context, key string) ([]byte, bool, error) {
	v, ok, err := s.kv.Get(ctx, key)
	if err != nil || !ok {
		return nil, ok, err
	}
	return v.Data, true, nil
}
