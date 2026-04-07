package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"did-service/config"
	"did-service/internal/api"
	"did-service/internal/api/handlers"
	"did-service/internal/repository"
	"did-service/internal/service"
	"did-service/pkg/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log := logger.New(cfg.LogLevel)

	dbRepo, err := repository.NewDIDRepository(cfg.DatabaseURL())
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to postgres")
	}
	defer dbRepo.Close()

	cacheRepo := repository.NewCacheRepository(cfg.RedisAddr(), cfg.RedisPassword, cfg.RedisTTLSeconds)
	defer cacheRepo.Close()

	cryptoSvc := service.NewCryptoService()
	didSvc := service.NewDIDService(dbRepo, cacheRepo, cryptoSvc)

	didHandler := handlers.NewDIDHandler(didSvc)
	healthHandler := handlers.NewHealthHandler(dbRepo, cacheRepo)

	router := api.NewRouter(log, didHandler, healthHandler)
	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Info().Str("port", cfg.AppPort).Msg("did service started")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server failed")
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("failed to shutdown server gracefully")
	}
	log.Info().Msg("service stopped")
}
