package domain_test

import (
	"github.com/axeltaglia/hexagonal1/internal/modules/product/core/domain"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestProduct_ChangePrice(t *testing.T) {
	// arrange
	p, pErr := domain.NewProduct("p1", 10000)

	// act
	chErr := p.ChangePrice(5000)

	// assert
	require.Nil(t, pErr)
	require.NotNil(t, p)
	require.ErrorIs(t, chErr, domain.ErrPriceReductionNotAllowed)
}
