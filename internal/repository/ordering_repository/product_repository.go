package ordering_repository

import (
	"context"
	"errors"

	"golang-indico/internal/entity/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type productRepository struct {
	db *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) *productRepository {
	return &productRepository{db: db}
}

func (r *productRepository) GetProductByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	query := `SELECT id, name, stock, price, created_at, updated_at FROM products WHERE id = $1`
	row := r.db.QueryRow(ctx, query, id)
	var p domain.Product
	err := row.Scan(&p.ID, &p.Name, &p.Stock, &p.Price, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &p, nil
}

// DeductStock uses SELECT FOR UPDATE to prevent race conditions.
// It atomically checks stock and decrements it, returning an error if stock is insufficient.
func (r *productRepository) DeductStock(ctx context.Context, productID uuid.UUID, quantity int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var currentStock int
	lockQuery := `SELECT stock FROM products WHERE id = $1 FOR UPDATE`
	err = tx.QueryRow(ctx, lockQuery, productID).Scan(&currentStock)
	if err != nil {
		return err
	}

	if currentStock < quantity {
		return ErrOutOfStock
	}

	updateQuery := `UPDATE products SET stock = stock - $1, updated_at = NOW() WHERE id = $2`
	_, err = tx.Exec(ctx, updateQuery, quantity, productID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *productRepository) ListProducts(ctx context.Context) ([]*domain.Product, error) {
	query := `SELECT id, name, stock, price, created_at, updated_at FROM products ORDER BY created_at DESC`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []*domain.Product
	for rows.Next() {
		var p domain.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Stock, &p.Price, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		products = append(products, &p)
	}
	return products, nil
}

var ErrOutOfStock = errors.New("OUT_OF_STOCK")
