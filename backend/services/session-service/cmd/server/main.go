package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	sessiongrpc "github.com/example/ecommerce-platform/backend/services/session-service/internal/transport/grpc"
	sessionv1 "github.com/parag/ecommerce/backend/shared/gen/go/ecommerce/session/v1"
	"google.golang.org/grpc"

	"github.com/example/ecommerce-platform/backend/services/session-service/internal/app"
	"github.com/example/ecommerce-platform/backend/services/session-service/internal/config"
	httptransport "github.com/example/ecommerce-platform/backend/services/session-service/internal/transport/http"
	platformmiddleware "github.com/parag/ecommerce/backend/shared/platform/middleware"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("session.config.load_failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	deps, err := app.NewDependencies(ctx, cfg, logger)
	if err != nil {
		logger.Error("session.dependencies.init_failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
		defer cancel()
		if err := deps.Close(shutdownCtx); err != nil {
			logger.Error("session.dependencies.close_failed", slog.String("error", err.Error()))
		}
	}()

	listener, err := net.Listen("tcp", cfg.GRPCAddress)
	if err != nil {
		logger.Error("session.grpc.listen_failed", "error", err)
		os.Exit(1)
	}
	rpcServer := grpc.NewServer(grpc.MaxRecvMsgSize(int(cfg.Ingest.MaxBodyBytes)))
	sessionv1.RegisterSessionServiceServer(rpcServer, &sessiongrpc.Handler{Ingest: deps.IngestUsecase})
	go func() {
		if err := rpcServer.Serve(listener); err != nil {
			logger.Error("session.grpc.serve_failed", "error", err)
			stop()
		}
	}()
	defer rpcServer.Stop()
	server := &http.Server{
		Addr:         cfg.HTTP.Address,
		Handler:      platformmiddleware.CORS(platformmiddleware.DefaultCORSConfig())(httptransport.NewRouter(deps.HTTPHandler)),
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
		IdleTimeout:  cfg.HTTP.IdleTimeout,
	}

	go func() {
		logger.Info("session.http.started", slog.String("addr", cfg.HTTP.Address))
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("session.http.listen_failed", slog.String("error", err.Error()))
			stop()
		}
	}()

	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("session.http.shutdown_failed", slog.String("error", err.Error()))
	}
}
