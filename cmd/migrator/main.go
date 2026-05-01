package main

import (
	"context"

	"golang-indico/config"
	"golang-indico/internal/migration"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/rs/zerolog/log"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Warn().Msg(".env file not found, using environment variables")
	}

	dbCfg := config.LoadDatabaseConfig()
	pool, err := pgxpool.New(context.Background(), dbCfg.DSN())
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer pool.Close()

	ctx := context.Background()

	if err := migration.RunMigrations(ctx, pool); err != nil {
		log.Fatal().Err(err).Msg("migration failed")
	}

	if err := migration.RunSeeders(ctx, pool); err != nil {
		log.Fatal().Err(err).Msg("seeder failed")
	}

	if err := migration.SeedTransactions(ctx, pool); err != nil {
		log.Fatal().Err(err).Msg("transaction seeder failed")
	}

	log.Info().Msg("migration and seeding done")
}
