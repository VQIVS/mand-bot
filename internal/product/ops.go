package product

import (
	"context"
)

type Repo interface {
	Create(ctx context.Context, product *Product) error
	GetByID(ctx context.Context, ID uint) (*Product, error)
	GetByCategoryID(ctx context.Context, categoryID uint) ([]*Product, error)
	Update(ctx context.Context, product *Product) error
	Delete(ctx context.Context, ID uint) error
}
