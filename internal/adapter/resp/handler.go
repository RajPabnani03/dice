package resp

import (
	"context"

	"github.com/dicedb/dice/internal/app"
)

type Handler struct {
	svc app.CommandService
}

func NewHandler(svc app.CommandService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Set(ctx context.Context, key string, val []byte) error {
	return h.svc.Set(ctx, key, val)
}

func (h *Handler) Get(ctx context.Context, key string) ([]byte, bool, error) {
	return h.svc.Get(ctx, key)
}
