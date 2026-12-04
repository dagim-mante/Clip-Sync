package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/dagim-mante/Clip-Sync/server/internal/auth"
	"github.com/dagim-mante/Clip-Sync/server/internal/clips"
	"github.com/dagim-mante/Clip-Sync/server/internal/config"
	"github.com/dagim-mante/Clip-Sync/server/internal/database"
	"github.com/dagim-mante/Clip-Sync/server/internal/devices"
	"github.com/dagim-mante/Clip-Sync/server/internal/httpapi"
	"github.com/dagim-mante/Clip-Sync/server/internal/store"
	"github.com/joho/godotenv"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	_ = godotenv.Load("../.env") // load .env file

	// load env into config
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// connect to DB
	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}

	// create store
	st := store.New(pool)

	// auth service and handlers
	auth_srv := auth.NewService(st, auth.Options{
		Secret:     []byte(cfg.JWTSecret),
		AccessTTL:  cfg.AccessTTL,
		RefreshTTL: cfg.RefreshTTL,
	})

	// setup router
	e := httpapi.New(httpapi.Deps{
		DB:          pool,
		Auth:        auth.NewHandler(auth_srv),
		RequireAuth: auth_srv.Middleware(),
		Devices:     devices.NewHandler(devices.NewService(st)),
		Clips:       clips.NewHandler(clips.NewService(st)),
	})

	// configure server
	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           e,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("server listening on", "addr", cfg.HTTPAddr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
