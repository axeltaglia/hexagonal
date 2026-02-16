package in

import "github.com/axeltaglia/hexagonal1/internal/modules/product/core/domain"

type ICreateProductUseCase interface {
	Execute(dto CreateProductDTO) (*domain.Product, error)
}

type CreateProductDTO struct {
	Name  string
	Price int64
}
