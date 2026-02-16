package domain

import (
	"github.com/google/uuid"
	"time"
)

type Product struct {
	id        uuid.UUID
	name      ProductName
	price     Money
	createdAt time.Time
	updatedAt time.Time
}

func (p *Product) ChangePrice(newPrice int64) error {
	mPrice, err := NewMoney(newPrice)
	if err != nil {
		return err
	}

	if mPrice < p.price {
		return ErrPriceReductionNotAllowed
	}

	p.price = mPrice
	return nil
}

func (p *Product) GetCreatedAt() time.Time {
	return p.createdAt
}

func (p *Product) GetUpdatedAt() time.Time {
	return p.updatedAt
}

func (p *Product) GetID() uuid.UUID {
	return p.id
}

func (p *Product) GetName() ProductName {
	return p.name
}

func (p *Product) GetPrice() Money {
	return p.price
}

func NewProduct(name string, price int64) (*Product, error) {
	id := uuid.New()
	now := time.Now().UTC()

	pName, err := NewProductName(name)
	if err != nil {
		return nil, err
	}

	mPrice, err := NewMoney(price)
	if err != nil {
		return nil, err
	}

	return &Product{
		id:        id,
		name:      pName,
		price:     mPrice,
		createdAt: now,
	}, nil
}

func RehidrateProduct(id uuid.UUID, name string, price int64, createdAt time.Time, updatedAt time.Time) (*Product, error) {
	pName, err := NewProductName(name)
	if err != nil {
		return nil, err
	}

	mPrice, err := NewMoney(price)
	if err != nil {
		return nil, err
	}

	return &Product{
		id:        id,
		name:      pName,
		price:     mPrice,
		createdAt: createdAt,
		updatedAt: updatedAt,
	}, nil
}
