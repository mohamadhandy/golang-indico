package migration

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

// RunSeeders inserts the initial limited-stock product if it does not already exist.
func RunSeeders(ctx context.Context, pool *pgxpool.Pool) error {
	log.Info().Msg("running seeders...")

	query := `
		INSERT INTO products (name, stock, price)
		SELECT 'Limited Edition Product', 100, 150000
		WHERE NOT EXISTS (SELECT 1 FROM products LIMIT 1)
	`
	if _, err := pool.Exec(ctx, query); err != nil {
		return err
	}

	log.Info().Msg("seeders completed")
	return nil
}
