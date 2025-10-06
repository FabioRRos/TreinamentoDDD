package datastore

import (
	"context"

	"github.com/fabioros/ddd/domain/entity"
)

// Aqui eu crio o contrato chamado "ProductDataStore"

// para create precisamos receber um context, um product e o ponteiro da entidade produto
type ProductDatastore interface {
	Create(ctx context.Context, product *entity.Product) error
}

// Aqui eu crio o "BANCO" que na vdd é o armazenamento
type Datastore struct {
	ProductData []entity.Product
}

func NewDatastore() *Datastore {
	return &Datastore{
		ProductData: make([]entity.Product, 0),
	}
}

// Aqui eum implemento a função CREATE.
func (ds *Datastore) Create(ctx context.Context, product *entity.Product) error {
	ds.ProductData = append(ds.ProductData, *product)

	return nil
}

func (ds *Datastore) View() []entity.Product {
	return ds.ProductData
}
