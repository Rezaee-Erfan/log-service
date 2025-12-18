package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/Rezaee-Erfan/log-service/internal/config"
	"github.com/Rezaee-Erfan/log-service/internal/handler"
	"github.com/Rezaee-Erfan/log-service/internal/middleware"
	"github.com/Rezaee-Erfan/log-service/internal/repository"
	"github.com/Rezaee-Erfan/log-service/internal/service"

	pb "github.com/Rezaee-Erfan/log-service/pkg/api/v1"
)

func main() {
	// 1. Initialization
	logger, _ := zap.NewProduction()
	defer logger.Sync()

	cfg, err := config.LoadFromEnv()
	if err != nil {
		logger.Fatal("failed to load config", zap.Error(err))
	}

	// 2. Database Connection
	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		logger.Fatal("failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		logger.Fatal("database unreachable", zap.Error(err))
	}

	// 3. Application Wiring
	repo := repository.NewPostgresRepository(db)
	srv := service.NewLogService(logger, repo, 100)
	srv.StartWorkers(cfg.WorkerCount)

	// 4. SERVER A: HTTP (REST) Setup
	httpHandler := handler.NewLogHandler(srv)
	r := chi.NewRouter()
	r.Use(middleware.RequestLogger(logger))
	r.Post("/logs", httpHandler.HandlePostLog)
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	httpServer := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.HTTPPort),
		Handler: r,
	}

	// 5. SERVER B: gRPC Setup
	// Listen on the TCP port (e.g., 9090)
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.GRPCPort))
	if err != nil {
		logger.Fatal("failed to listen for gRPC", zap.Error(err))
	}

	grpcServer := grpc.NewServer()
	grpcHandler := handler.NewGrpcHandler(srv)

	// Register the handler with the generated server code
	pb.RegisterLogServiceServer(grpcServer, grpcHandler)

	reflection.Register(grpcServer)

	// 6. Start Servers (in Goroutines)

	// Start HTTP
	go func() {
		logger.Info("starting http server", zap.Int("port", cfg.HTTPPort))
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal("http server crash", zap.Error(err))
		}
	}()

	// Start gRPC
	go func() {
		logger.Info("starting grpc server", zap.Int("port", cfg.GRPCPort))
		if err := grpcServer.Serve(lis); err != nil {
			logger.Fatal("grpc server crash", zap.Error(err))
		}
	}()

	// 7. Graceful Shutdown Logic
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	<-quit
	logger.Info("shutdown signal received")

	// Create a timeout for shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Shutdown HTTP
	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Error("http shutdown error", zap.Error(err))
	}

	// Shutdown gRPC
	// GracefulStop waits for pending RPCs to finish
	grpcServer.GracefulStop()

	// Drain Workers
	logger.Info("draining worker pool...")
	srv.Shutdown()
	logger.Info("server exited successfully")
}
