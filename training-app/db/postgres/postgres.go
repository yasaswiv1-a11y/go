package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"net/url"
	"time"

	_ "github.com/lib/pq"

	"training-app/models"
	"training-app/utils"
)

type Store struct {
	db *sql.DB
}

func New(cfg utils.Config) (*Store, error) {
	connectionURL := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.DBUser, cfg.DBPassword),
		Host:   net.JoinHostPort(cfg.DBHost, cfg.DBPort),
		Path:   cfg.DBName,
	}

	query := connectionURL.Query()
	query.Set("sslmode", "disable")
	connectionURL.RawQuery = query.Encode()

	db, err := sql.Open("postgres", connectionURL.String())
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL connection: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping PostgreSQL: %w", err)
	}

	return &Store{db: db}, nil
}

func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) Create(ctx context.Context, product models.Product) (models.Product, error) {
	query := `
		INSERT INTO practice.products (product_id, name, category, price, stock)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING product_id, name, category, price, stock
	`

	err := s.db.QueryRowContext(
		ctx,
		query,
		product.ID,
		product.Name,
		product.Category,
		product.Price,
		product.Stock,
	).Scan(
		&product.ID,
		&product.Name,
		&product.Category,
		&product.Price,
		&product.Stock,
	)
	if err != nil {
		return models.Product{}, fmt.Errorf("create product: %w", err)
	}

	return product, nil
}

func (s *Store) GetByID(ctx context.Context, id int) (models.Product, error) {
	var product models.Product

	query := `
		SELECT product_id, name, category, price, stock
		FROM practice.products
		WHERE product_id = $1
	`

	err := s.db.QueryRowContext(ctx, query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Category,
		&product.Price,
		&product.Stock,
	)
	if err != nil {
		return models.Product{}, fmt.Errorf("get product by ID: %w", err)
	}

	return product, nil
}

func (s *Store) List(ctx context.Context) ([]models.Product, error) {
	query := `
		SELECT product_id, name, category, price, stock
		FROM practice.products
		ORDER BY product_id
	`

	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	products := make([]models.Product, 0)
	for rows.Next() {
		var product models.Product
		if err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Category,
			&product.Price,
			&product.Stock,
		); err != nil {
			return nil, fmt.Errorf("read product row: %w", err)
		}
		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("finish reading products: %w", err)
	}

	return products, nil
}

func (s *Store) Update(ctx context.Context, product models.Product) (models.Product, error) {
	query := `
		UPDATE practice.products
		SET name = $1, category = $2, price = $3, stock = $4
		WHERE product_id = $5
		RETURNING product_id, name, category, price, stock
	`

	err := s.db.QueryRowContext(
		ctx,
		query,
		product.Name,
		product.Category,
		product.Price,
		product.Stock,
		product.ID,
	).Scan(
		&product.ID,
		&product.Name,
		&product.Category,
		&product.Price,
		&product.Stock,
	)
	if err != nil {
		return models.Product{}, fmt.Errorf("update product: %w", err)
	}

	return product, nil
}

func (s *Store) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM practice.products WHERE product_id = $1`

	result, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted product: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("delete product: %w", sql.ErrNoRows)
	}

	return nil
}
