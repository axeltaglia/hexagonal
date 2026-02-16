package domain_test

import (
	"github.com/axeltaglia/hexagonal1/internal/modules/product/core/domain"
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestToString_Success(t *testing.T) {
	// arrange
	m := domain.Money(105)

	// act
	s := m.ToString()

	// assert
	assert.Equal(t, "$105", s)
}
