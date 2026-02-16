package usecases_test

import (
	"context"
	"github.com/axeltaglia/hexagonal1/internal/modules/product/core/domain"
	"github.com/axeltaglia/hexagonal1/internal/modules/product/core/ports/in"
	"github.com/axeltaglia/hexagonal1/internal/modules/product/core/usecases"
	"github.com/axeltaglia/hexagonal1/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestCreateProductUC_Execute_with_product_already_exists_error(t *testing.T) {
	// arrange
	repo := mocks.NewProductRepository(t)
	uc := usecases.NewCreateProductUseCase(repo)
	existent, errP := domain.NewProduct("repeated", 100)
	repo.On("FindByName", mock.Anything, "repeated").Return(existent, nil).Once()

	// act
	p, err := uc.Execute(context.Background(), in.CreateProductDTO{
		Name:  "repeated",
		Price: 100,
	})

	// assert
	require.Nil(t, errP)
	require.Nil(t, p)
	require.ErrorIs(t, err, usecases.ErrProductAlreadyExists)
}

func TestCreateProductUC_Execute_with_repository_failure_in_find_by_name(t *testing.T) {
	// arrange
	repo := mocks.NewProductRepository(t)
	uc := usecases.NewCreateProductUseCase(repo)
	repo.On("FindByName", mock.Anything).Return(nil, assert.AnError).Once()

	// act
	p, err := uc.Execute(context.Background(), in.CreateProductDTO{
		Name:  "p1",
		Price: 100,
	})

	// assert
	require.NotNil(t, err)
	require.Nil(t, p)
	repo.AssertNotCalled(t, "Save", mock.Anything)
}

func TestCreateProductUC_Execute_with_repository_failure_in_save(t *testing.T) {
	// arrange
	repo := mocks.NewProductRepository(t)
	uc := usecases.NewCreateProductUseCase(repo)
	repo.On("FindByName", mock.Anything).Return(nil, nil).Once()
	repo.On("Save", mock.Anything).Return(nil, assert.AnError).Once()

	// act
	p, err := uc.Execute(context.Background(), in.CreateProductDTO{
		Name:  "p1",
		Price: 100,
	})

	// assert
	require.NotNil(t, err)
	require.Nil(t, p)
}

func TestCreateProductUC_Execute_with_invalid_data(t *testing.T) {
	// arrange
	repo := mocks.NewProductRepository(t)
	uc := usecases.NewCreateProductUseCase(repo)
	repo.On("FindByName", "esteesunnombremuylaaaaargo").Return(nil, nil).Once()

	// act
	p, err := uc.Execute(context.Background(), in.CreateProductDTO{
		Name:  "esteesunnombremuylaaaaargo",
		Price: 100,
	})

	// assert
	require.NotNil(t, err)
	require.Nil(t, p)
	require.ErrorIs(t, err, usecases.ErrInvalidProductData)
}

func TestCreateProductUC_Execute_with_success_creation(t *testing.T) {
	// arrange
	repo := mocks.NewProductRepository(t)
	uc := usecases.NewCreateProductUseCase(repo)
	repo.On("FindByName", "new").Return(nil, nil).Once()
	repo.On("Save", mock.Anything).Return(func(p *domain.Product) *domain.Product {
		return p
	}, nil).Once()

	// act
	execute, err := uc.Execute(context.Background(), in.CreateProductDTO{
		Name:  "new",
		Price: 100,
	})

	// assert
	require.Nil(t, err)
	require.NotNil(t, execute)
	require.Equal(t, "new", execute.GetName().String())
	require.Equal(t, "$100", execute.GetPrice().ToString())
}
