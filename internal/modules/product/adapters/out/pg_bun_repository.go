package out

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/uptrace/bun"

	"github.com/axeltaglia/hexagonal1/internal/modules/product/core/domain"
)

// pgProduct is the DB representation of domain.Product
type pgProduct struct {
	bun.BaseModel `bun:"table:products,alias:p"`

	ID        uuid.UUID `bun:"id,pk,type:uuid"`
	Name      string    `bun:"name"`
	Price     int64     `bun:"price"`
	CreatedAt time.Time `bun:"created_at,nullzero"`
	UpdatedAt time.Time `bun:"updated_at,nullzero"`
}

// PgBunRepository implements out.ProductRepository using bun and Postgres
type PgBunRepository struct {
	db *bun.DB
}

func (r *PgBunRepository) Save(product *domain.Product) (*domain.Product, error) {
	pgProduct := fromDomain(product)
	_, err := r.db.NewInsert().Model(pgProduct).Exec(context.Background())
	if err != nil {
		return nil, err
	}
	return pgProduct.toDomain(), nil
}

func (r *PgBunRepository) FindByName(name string) (*domain.Product, error) {
	var p pgProduct
	err := r.db.NewSelect().Model(&p).Where("name = ?", name).Limit(1).Scan(context.Background())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return p.toDomain(), nil
}

func (r *PgBunRepository) Update(product *domain.Product) (*domain.Product, error) {
	p := fromDomain(product)
	_, err := r.db.NewUpdate().Model(p).Where("id = ?", p.ID).Exec(context.Background())
	if err != nil {
		return nil, err
	}
	return p.toDomain(), nil
}

func NewPgBunRepository(db *bun.DB) *PgBunRepository {
	return &PgBunRepository{db: db}
}

// Insert with ON CONFLICT DO NOTHING is not desired; we assume Save is for new records
func (p *pgProduct) toDomain() *domain.Product {
	product, err := domain.RehidrateProduct(p.ID, p.Name, p.Price, p.CreatedAt, p.UpdatedAt)
	if err != nil {
		panic(err) // This should never happen, as we assume the DB data is valid
	}
	return product
}

func fromDomain(d *domain.Product) *pgProduct {
	return &pgProduct{
		ID:        d.GetID(),
		Name:      string(d.GetName()),
		Price:     int64(d.GetPrice()),
		CreatedAt: d.GetCreatedAt(),
		UpdatedAt: d.GetUpdatedAt(),
	}
}
