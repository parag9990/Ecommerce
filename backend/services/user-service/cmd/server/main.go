package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/parag/ecommerce/backend/shared/platform/cleanup"

	_ "github.com/go-sql-driver/mysql"
	"github.com/parag/ecommerce/backend/services/user-service/internal/config"
	"github.com/parag/ecommerce/backend/services/user-service/internal/events"
	"github.com/parag/ecommerce/backend/services/user-service/internal/observability"
	"github.com/parag/ecommerce/backend/services/user-service/internal/repository"
	transportgrpc "github.com/parag/ecommerce/backend/services/user-service/internal/transport/grpc"
	"github.com/parag/ecommerce/backend/services/user-service/internal/usecase"
	userv1 "github.com/parag/ecommerce/backend/shared/gen/go/ecommerce/user/v1"
	grpcgo "google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

func main() {
	if err := run(context.Background()); err != nil {
		slog.Error("user_service_exit", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	logger := newLogger(cfg.Log.Level)
	serviceMetrics := observability.NewMetrics()
	logger.InfoContext(ctx, "user_service_starting", slog.String("config", cfg.String()))

	db, err := openDatabase(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer cleanup.Close(db)

	userRepo, err := repository.NewMySQLUserRepository(db, repository.WithLogger(logger))
	if err != nil {
		return err
	}
	sellerRepo, err := repository.NewMySQLSellerRepository(db, repository.WithLogger(logger))
	if err != nil {
		return err
	}
	addressRepo, err := repository.NewMySQLAddressRepository(db, repository.WithLogger(logger))
	if err != nil {
		return err
	}
	outboxRepo, err := repository.NewMySQLOutboxRepository(db, repository.WithLogger(logger))
	if err != nil {
		return err
	}
	serviceMetrics.RegisterOutboxStats(outboxRepo, logger)
	recorderConfig := events.RecorderConfig{
		Enabled: cfg.Events.Enabled,
		Topic:   cfg.Events.Topic,
		Logger:  logger,
		Metrics: serviceMetrics,
	}
	eventRecorder, err := events.NewOutboxRecorder(outboxRepo, recorderConfig)
	if err != nil {
		return err
	}
	unitOfWork, err := repository.NewMySQLUnitOfWork(db, recorderConfig, repository.WithLogger(logger))
	if err != nil {
		return err
	}
	userService, err := usecase.NewService(
		userRepo,
		addressRepo,
		sellerRepo,
		usecase.WithLogger(logger),
		usecase.WithValidationPhoneRegion(cfg.Validation.PhoneRegion),
		usecase.WithEventRecorder(eventRecorder),
		usecase.WithUnitOfWork(unitOfWork),
	)
	if err != nil {
		return err
	}

	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()

	workerDone, publisher, err := startOutboxWorker(runCtx, cfg, outboxRepo, logger, serviceMetrics)
	if err != nil {
		return err
	}
	if publisher != nil {
		defer func() {
			if closer, ok := publisher.(events.ClosePublisher); ok {
				if err := closer.Close(); err != nil {
					logger.WarnContext(ctx, "event_publisher_close_failed", slog.String("error_type", fmt.Sprintf("%T", err)))
				}
			}
		}()
	}

	listener, err := net.Listen("tcp", cfg.GRPC.Address)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", cfg.GRPC.Address, err)
	}
	adminListener, err := net.Listen("tcp", cfg.HTTP.Address)
	if err != nil {
		return fmt.Errorf("listen on admin address %s: %w", cfg.HTTP.Address, err)
	}

	grpcServer := grpcgo.NewServer(transportgrpc.ServerOptions(logger, serviceMetrics.GRPC.UnaryServerInterceptor(logger))...)
	userv1.RegisterUserServiceServer(grpcServer, transportgrpc.NewServer(userService, transportgrpc.WithLogger(logger)))
	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	healthServer.SetServingStatus(userv1.UserService_ServiceDesc.ServiceName, healthpb.HealthCheckResponse_SERVING)
	if cfg.GRPC.Reflection {
		reflection.Register(grpcServer)
	}
	adminServer := newAdminServer(cfg.HTTP, db, serviceMetrics, userService, userRepo, sellerRepo)

	serveErr := make(chan error, 1)
	go func() {
		logger.InfoContext(ctx, "user_service_grpc_listening", slog.String("address", cfg.GRPC.Address))
		serveErr <- grpcServer.Serve(listener)
	}()
	adminErr := make(chan error, 1)
	go func() {
		logger.InfoContext(ctx, "user_service_admin_http_listening", slog.String("address", cfg.HTTP.Address))
		adminErr <- adminServer.Serve(adminListener)
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(signals)

	select {
	case sig := <-signals:
		logger.InfoContext(ctx, "user_service_shutdown_requested", slog.String("signal", sig.String()))
		healthServer.SetServingStatus("", healthpb.HealthCheckResponse_NOT_SERVING)
		healthServer.SetServingStatus(userv1.UserService_ServiceDesc.ServiceName, healthpb.HealthCheckResponse_NOT_SERVING)
		cancelRun()
		waitForOutboxWorker(ctx, workerDone, cfg.GRPC.ShutdownTimeout, logger)
		return errors.Join(
			shutdownAdminServer(ctx, adminServer, cfg.GRPC.ShutdownTimeout),
			gracefulStop(grpcServer, cfg.GRPC.ShutdownTimeout),
		)
	case err := <-serveErr:
		cancelRun()
		waitForOutboxWorker(ctx, workerDone, cfg.GRPC.ShutdownTimeout, logger)
		_ = shutdownAdminServer(ctx, adminServer, cfg.GRPC.ShutdownTimeout)
		if errors.Is(err, grpcgo.ErrServerStopped) {
			return nil
		}
		return fmt.Errorf("serve grpc: %w", err)
	case err := <-adminErr:
		cancelRun()
		waitForOutboxWorker(ctx, workerDone, cfg.GRPC.ShutdownTimeout, logger)
		_ = gracefulStop(grpcServer, cfg.GRPC.ShutdownTimeout)
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("serve admin http: %w", err)
	}
}

func startOutboxWorker(ctx context.Context, cfg config.Config, outboxRepo events.OutboxRepository, logger *slog.Logger, metrics events.Metrics) (<-chan error, events.Publisher, error) {
	if !cfg.OutboxWorker.Enabled {
		return nil, nil, nil
	}

	publisher, err := events.NewPublisher(cfg.Events.Provider, cfg.RabbitMQ.URL, cfg.Kafka.Brokers, cfg.Events.Topic, cfg.Events.DeadLetterTopic)
	if err != nil {
		return nil, nil, err
	}

	worker, err := events.NewOutboxWorker(outboxRepo, publisher, events.WorkerConfig{
		BatchSize:       cfg.OutboxWorker.BatchSize,
		PollInterval:    cfg.OutboxWorker.PollInterval,
		LockTTL:         cfg.OutboxWorker.LockTTL,
		MaxAttempts:     cfg.OutboxWorker.MaxAttempts,
		PublishTimeout:  cfg.OutboxWorker.PublishTimeout,
		DeadLetterTopic: cfg.Events.DeadLetterTopic,
		Logger:          logger,
		Metrics:         metrics,
	})
	if err != nil {
		if closer, ok := publisher.(events.ClosePublisher); ok {
			_ = closer.Close()
		}
		return nil, nil, err
	}

	done := make(chan error, 1)
	go func() {
		logger.InfoContext(ctx, "user_outbox_worker_started",
			slog.String("provider", cfg.Events.Provider),
			slog.String("topic", cfg.Events.Topic),
		)
		done <- worker.Run(ctx)
	}()
	return done, publisher, nil
}

func waitForOutboxWorker(ctx context.Context, done <-chan error, timeout time.Duration, logger *slog.Logger) {
	if done == nil {
		return
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case err := <-done:
		if err != nil && !errors.Is(err, context.Canceled) {
			logger.WarnContext(ctx, "user_outbox_worker_stopped_with_error", slog.String("error_type", fmt.Sprintf("%T", err)))
		}
	case <-timer.C:
		logger.WarnContext(ctx, "user_outbox_worker_shutdown_timeout")
	}
}

func openDatabase(ctx context.Context, cfg config.DatabaseConfig) (*sql.DB, error) {
	db, err := sql.Open("mysql", cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("open mysql: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	pingCtx, cancel := context.WithTimeout(ctx, cfg.PingTimeout)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		cleanup.Close(db)
		return nil, fmt.Errorf("ping mysql: %w", err)
	}
	return db, nil
}

func gracefulStop(server *grpcgo.Server, timeout time.Duration) error {
	done := make(chan struct{})
	go func() {
		server.GracefulStop()
		close(done)
	}()

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case <-done:
		return nil
	case <-timer.C:
		server.Stop()
		return errors.New("grpc graceful shutdown timed out")
	}
}

func newLogger(level string) *slog.Logger {
	var slogLevel slog.Level
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		slogLevel = slog.LevelDebug
	case "warn", "warning":
		slogLevel = slog.LevelWarn
	case "error":
		slogLevel = slog.LevelError
	default:
		slogLevel = slog.LevelInfo
	}

	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slogLevel}))
}
