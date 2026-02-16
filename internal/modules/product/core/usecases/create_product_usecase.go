package usecases

import (
	"fmt"
	"github.com/axeltaglia/hexagonal1/internal/modules/product/core/domain"
	"github.com/axeltaglia/hexagonal1/internal/modules/product/core/ports/in"
	"github.com/axeltaglia/hexagonal1/internal/modules/product/core/ports/out"
)

type createProductUC struct {
	repo out.ProductRepository
}

func (uc *createProductUC) Execute(dto in.CreateProductDTO) (*domain.Product, error) {
	existent, err := uc.repo.FindByName(dto.Name)
	if err != nil {
		return nil, err
	}

	if existent != nil {
		return nil, ErrProductAlreadyExists
	}

	product, err := domain.NewProduct(dto.Name, dto.Price)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidProductData, err)
	}

	savedProduct, err := uc.repo.Save(product)
	if err != nil {
		return nil, err
	}

	return savedProduct, nil
}

func NewCreateProductUseCase(repo out.ProductRepository) in.ICreateProductUseCase {
	return &createProductUC{
		repo: repo,
	}
}
