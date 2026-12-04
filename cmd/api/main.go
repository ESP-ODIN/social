package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"social/config"
	"social/db"
	repositoryimpl "social/internal/repository/implementation"
	"social/internal/router"
	serviceimpl "social/internal/service/implementation"

	"github.com/ESP-ODIN/authkit-go"
	"github.com/joho/godotenv"
)

// @title						Social API
// @version					1.0
// @description				Social networking component of the ODIN application.
// @BasePath					/
//
// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				JWT issued by Auth, sent as "Bearer <token>".
func main() {
	_ = godotenv.Load() // .env optionnel : absent en Docker/CI, les variables viennent alors de l'environnement
	if err := run(); err != nil {
		slog.Error("API stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	authenticator, err := authkit.New(authkit.Config{JWKSURL: cfg.AuthJWKSURL, Issuer: cfg.AuthIssuer, Audience: cfg.AuthAudience})
	if err != nil {
		return fmt.Errorf("initialize authentication: %w", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()
	slog.Info("connected to database")

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router.New(pool, serviceimpl.NewPostService(repositoryimpl.NewPostRepository(pool)), serviceimpl.NewLikeService(repositoryimpl.NewLikeRepository(pool)), serviceimpl.NewCommentService(repositoryimpl.NewCommentRepository(pool)), serviceimpl.NewBookmarkService(repositoryimpl.NewBookmarkRepository(pool)), serviceimpl.NewReportService(repositoryimpl.NewReportRepository(pool)), serviceimpl.NewMarketplaceClient(cfg.MarketplaceURL), serviceimpl.NewProfilesService(repositoryimpl.NewProfileRepository(pool)), serviceimpl.NewNotificationService(repositoryimpl.NewNotificationRepository(pool)), authenticator),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	listener, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		return err
	}
	serveErr := make(chan error, 1)
	go func() { serveErr <- server.Serve(listener) }()
	slog.Info("API listening", "address", listener.Addr().String())
	select {
	case err := <-serveErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		stop()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return err
		}
		slog.Info("API stopped")
		return nil
	}
}
