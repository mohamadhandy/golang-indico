package migration

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

func RunMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	log.Info().Msg("running migrations...")

	queries := []string{
		`CREATE TABLE IF NOT EXISTS products (
			id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name        VARCHAR(255) NOT NULL,
			stock       INT NOT NULL DEFAULT 0,
			price       NUMERIC(15,2) NOT NULL DEFAULT 0,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS orders (
			id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			product_id  UUID NOT NULL REFERENCES products(id),
			user_id     VARCHAR(255) NOT NULL,
			quantity    INT NOT NULL DEFAULT 1,
			total_price NUMERIC(15,2) NOT NULL DEFAULT 0,
			status      VARCHAR(50) NOT NULL DEFAULT 'pending',
			created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_orders_product_id ON orders(product_id)`,
		`CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id)`,

		`CREATE TABLE IF NOT EXISTS transactions (
			id           BIGSERIAL PRIMARY KEY,
			merchant_id  VARCHAR(100) NOT NULL,
			amount_cents BIGINT NOT NULL DEFAULT 0,
			fee_cents    BIGINT NOT NULL DEFAULT 0,
			status       VARCHAR(50) NOT NULL DEFAULT 'paid',
			paid_at      TIMESTAMPTZ
		)`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_merchant_id ON transactions(merchant_id)`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_paid_at ON transactions(paid_at)`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_status_paid_at ON transactions(status, paid_at)`,

		`CREATE TABLE IF NOT EXISTS settlements (
			id            BIGSERIAL PRIMARY KEY,
			merchant_id   VARCHAR(100) NOT NULL,
			date          DATE NOT NULL,
			gross_cents   BIGINT NOT NULL DEFAULT 0,
			fee_cents     BIGINT NOT NULL DEFAULT 0,
			net_cents     BIGINT NOT NULL DEFAULT 0,
			txn_count     BIGINT NOT NULL DEFAULT 0,
			generated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			unique_run_id VARCHAR(100) NOT NULL,
			CONSTRAINT uq_settlements_merchant_date UNIQUE (merchant_id, date)
		)`,

		`CREATE TABLE IF NOT EXISTS jobs (
			id           VARCHAR(100) PRIMARY KEY,
			status       VARCHAR(50) NOT NULL DEFAULT 'QUEUED',
			from_date    DATE NOT NULL,
			to_date      DATE NOT NULL,
			total        BIGINT NOT NULL DEFAULT 0,
			processed    BIGINT NOT NULL DEFAULT 0,
			result_path  TEXT NOT NULL DEFAULT '',
			created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
	}

	for _, q := range queries {
		if _, err := pool.Exec(ctx, q); err != nil {
			return err
		}
	}

	log.Info().Msg("migrations completed")
	return nil
}
