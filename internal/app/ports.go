package app

import (
	"context"

	"github.com/dicedb/dice/internal/domain"
)

type KVStore interface {
	Get(ctx context.Context, key string) (domain.Value, bool, error)
	Set(ctx context.Context, key string, val domain.Value) error
}

type CommandService interface {
	Set(ctx context.Context, key string, val []byte) error
	Get(ctx context.Context, key string) ([]byte, bool, error)
}
