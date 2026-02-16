package out

import (
	"context"
	"github.com/axeltaglia/hexagonal1/internal/modules/product/core/domain"
)

type ProductRepository interface {
	Save(ctx context.Context, product *domain.Product) (*domain.Product, error)
	FindByName(ctx context.Context, name string) (*domain.Product, error)
	Update(ctx context.Context, product *domain.Product) (*domain.Product, error)
}
