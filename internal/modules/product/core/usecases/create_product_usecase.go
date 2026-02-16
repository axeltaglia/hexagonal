package usecases

import (
	"context"
	"fmt"
	"github.com/axeltaglia/hexagonal1/internal/modules/product/core/domain"
	"github.com/axeltaglia/hexagonal1/internal/modules/product/core/ports/in"
	"github.com/axeltaglia/hexagonal1/internal/modules/product/core/ports/out"
)

type createProductUC struct {
	repo out.ProductRepository
}

func (uc *createProductUC) Execute(ctx context.Context, dto in.CreateProductDTO) (*domain.Product, error) {
	existent, err := uc.repo.FindByName(ctx, dto.Name)
	if err != nil {
		return nil, ErrRepositoryFailure
	}

	if existent != nil {
		return nil, ErrProductAlreadyExists
	}

	product, err := domain.NewProduct(dto.Name, dto.Price)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidProductData, err)
	}

	savedProduct, err := uc.repo.Save(ctx, product)
	if err != nil {
		return nil, ErrRepositoryFailure
	}

	return savedProduct, nil
}

func NewCreateProductUseCase(repo out.ProductRepository) in.ICreateProductUseCase {
	return &createProductUC{
		repo: repo,
	}
}
