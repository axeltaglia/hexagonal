package out

import "github.com/axeltaglia/hexagonal1/internal/modules/product/core/domain"

type ProductRepository interface {
	Save(product *domain.Product) (*domain.Product, error)
	FindByName(name string) (*domain.Product, error)
	Update(product *domain.Product) (*domain.Product, error)
}
