// internal/memo/repository.go
package memo

import (
	"context"
)

type Repository interface {
	Save(ctx context.Context, memo Memo) error
	List(ctx context.Context) ([]Memo, error)
	FindByID(ctx context.Context, id string) (Memo, error)
	Delete(ctx context.Context, id string) error
}
