package db

import (
	"context"

	"training-app/models"
)

type ProductRepository interface {
	Ping(ctx context.Context) error
	Create(ctx context.Context, product models.Product) (models.Product, error)
	GetByID(ctx context.Context, id int) (models.Product, error)
	List(ctx context.Context) ([]models.Product, error)
	Update(ctx context.Context, product models.Product) (models.Product, error)
	Delete(ctx context.Context, id int) error
	Close() error
}
