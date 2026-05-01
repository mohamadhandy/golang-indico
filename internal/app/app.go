package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang-indico/config"
	v1 "golang-indico/internal/handler/http/v1"
	"golang-indico/internal/repository/ordering_repository"
	"golang-indico/internal/repository/settlement_repository"
	"golang-indico/internal/service/ordering_service"
	"golang-indico/internal/service/settlement_service"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func Run() {
	appCfg := config.LoadAppConfig()
	logCfg := config.LoadLogConfig()
	dbCfg := config.LoadDatabaseConfig()

	setupLogger(logCfg)

	pool, err := pgxpool.New(context.Background(), dbCfg.DSN())
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatal().Err(err).Msg("database ping failed")
	}
	log.Info().Msg("database connected")

	productRepo := ordering_repository.NewProductRepository(pool)
	orderRepo := ordering_repository.NewOrderRepository(pool)
	orderSvc := ordering_service.NewOrderService(orderRepo, productRepo)
	productSvc := ordering_service.NewProductService(productRepo)
	orderHandler := v1.NewOrderHandler(orderSvc)
	productHandler := v1.NewProductHandler(productSvc)

	txnRepo := settlement_repository.NewTransactionRepository(pool)
	settlRepo := settlement_repository.NewSettlementRepository(pool)
	jobRepo := settlement_repository.NewJobRepository(pool)
	settlSvc := settlement_service.NewSettlementService(txnRepo, settlRepo, jobRepo)
	jobHandler := v1.NewJobHandler(settlSvc)

	if config.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	v1.RegisterRoutes(r, orderHandler, productHandler, jobHandler)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", appCfg.HTTPPort),
		Handler: r,
	}

	go func() {
		log.Info().Msgf("server starting on port %s", appCfg.HTTPPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server failed")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal().Err(err).Msg("server shutdown failed")
	}
	log.Info().Msg("server exited gracefully")
}

func setupLogger(cfg config.LogConfig) {
	zerolog.TimeFieldFormat = zerolog.TimeFormatUnix
	level, err := zerolog.ParseLevel(cfg.Level)
	if err != nil {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
}
