package in

import "github.com/axeltaglia/hexagonal1/internal/modules/product/core/domain"

type IUpdateProductUseCase interface {
	Execute(dto UpdateProductDTO) (*domain.Product, error)
}

type UpdateProductDTO struct {
	NewName  string
	NewPrice int64
}
