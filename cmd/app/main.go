package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	appcfg "github.com/pararti/effective-mobile/internal/config"
	apphttp "github.com/pararti/effective-mobile/internal/http"
	"github.com/pararti/effective-mobile/internal/repository"
	"github.com/pararti/effective-mobile/internal/service"
)

func main() {
	cfg, err := appcfg.Load()
	if err != nil {
		panic(err)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: parseLevel(cfg.LogLevel)}))
	logger.Info("starting application", "listen", cfg.ListenAddress)

	ctx := context.Background()
	pool, err := repository.NewPool(ctx, cfg.DSN())
	if err != nil {
		logger.Error("db connect failed", "err", err)
		os.Exit(1)
	}
	defer pool.Close()
	logger.Info("db connected successfully")

	repoSub := repository.NewSubscriptionsRepo(pool)
	repoSvc := repository.NewServicesRepo(pool)
	svc := service.New(repoSub, repoSvc, logger)
	router := apphttp.NewRouter(svc, logger)

	srv := &http.Server{Addr: cfg.ListenAddress, Handler: router, ReadHeaderTimeout: 5 * time.Second}

	go func() {
		logger.Info("starting http server", "addr", cfg.ListenAddress)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	ctxShutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctxShutdown)
}

func parseLevel(lvl string) slog.Leveler {
	switch lvl {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
