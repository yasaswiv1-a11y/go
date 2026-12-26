package services

import (
	"context"

	"training-app/db"
	"training-app/models"
)

type ProductService struct {
	repository db.ProductRepository
}

func NewProductService(repository db.ProductRepository) *ProductService {
	return &ProductService{repository: repository}
}

func (s *ProductService) Create(ctx context.Context, product models.Product) (models.Product, error) {
	return s.repository.Create(ctx, product)
}

func (s *ProductService) GetByID(ctx context.Context, id int) (models.Product, error) {
	return s.repository.GetByID(ctx, id)
}

func (s *ProductService) List(ctx context.Context) ([]models.Product, error) {
	return s.repository.List(ctx)
}

func (s *ProductService) Update(ctx context.Context, product models.Product) (models.Product, error) {
	return s.repository.Update(ctx, product)
}

func (s *ProductService) Delete(ctx context.Context, id int) error {
	return s.repository.Delete(ctx, id)
}
