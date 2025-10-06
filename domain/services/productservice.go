package services

import (
	"context"

	"github.com/fabioros/ddd/domain/entity"
	"github.com/fabioros/ddd/domain/repositoy"
)

type ProductService interface {
	CreateProduct(product *entity.Product) error
	ViewProducts() []entity.Product
}

type productService struct {
	productRepository repositoy.ProductRepository
}

func NewProductService(repo repositoy.ProductRepository) ProductService {
	return &productService{
		productRepository: repo,
	}
}

func (s *productService) ViewProducts() []entity.Product {
	return s.productRepository.View()
}

func (s *productService) CreateProduct(product *entity.Product) error {
	return s.productRepository.Create(context.Background(), product)
}
