package repositoy

import (
	"context"

	"github.com/fabioros/ddd/domain/entity"
	"github.com/fabioros/ddd/infrastructure/datastore"
)

type ProductRepository interface {
	Create(ctx context.Context, product *entity.Product) error
	View() []entity.Product
}

type productRepository struct {
	datastore *datastore.Datastore
}

func NewProductRepository(ds *datastore.Datastore) ProductRepository {
	return &productRepository{
		datastore: ds,
	}
}

func (pr *productRepository) Create(ctx context.Context, product *entity.Product) error {
	return pr.datastore.Create(ctx, product)
}

func (pr *productRepository) View() []entity.Product {
	return pr.datastore.View()
}
