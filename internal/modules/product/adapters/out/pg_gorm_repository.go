package out

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/axeltaglia/hexagonal1/internal/modules/product/core/domain"
)

// Product is the GORM DB model for domain.Product
type Product struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name      string    `gorm:"size:40;not null"`
	Price     int64     `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// toDomain converts Product to domain.Product
func (g *Product) toDomain() (*domain.Product, error) {
	return domain.RehidrateProduct(g.ID, g.Name, g.Price, g.CreatedAt, g.UpdatedAt)
}

// fromDomain converts domain.Product to Product
func fromDomainGORM(d *domain.Product) *Product {
	return &Product{
		ID:        d.GetID(),
		Name:      string(d.GetName()),
		Price:     int64(d.GetPrice()),
		CreatedAt: d.GetCreatedAt(),
		UpdatedAt: d.GetUpdatedAt(),
	}
}

// PgGormRepository implements ProductRepository using GORM
type PgGormRepository struct {
	db *gorm.DB
}

func NewPgGormRepository(db *gorm.DB) *PgGormRepository {
	return &PgGormRepository{db: db}
}

func (r *PgGormRepository) Save(product *domain.Product) (*domain.Product, error) {
	ctx := context.Background()
	gp := fromDomainGORM(product)
	if err := r.db.WithContext(ctx).Create(gp).Error; err != nil {
		return nil, err
	}
	return gp.toDomain()
}

func (r *PgGormRepository) FindByName(name string) (*domain.Product, error) {
	ctx := context.Background()
	var gp Product
	if err := r.db.WithContext(ctx).Where("name = ?", name).First(&gp).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return gp.toDomain()
}

func (r *PgGormRepository) Update(product *domain.Product) (*domain.Product, error) {
	ctx := context.Background()
	gp := fromDomainGORM(product)
	if err := r.db.WithContext(ctx).Save(gp).Error; err != nil {
		return nil, err
	}
	return gp.toDomain()
}
