package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/gorm"

	"git.epam.com/go-language-global-mentoring-program/pkg/fakedata"
	"go.uber.org/zap"

	"git.epam.com/go-language-global-mentoring-program/cmd/server/internal"
	"git.epam.com/go-language-global-mentoring-program/cmd/server/setup"
	"git.epam.com/go-language-global-mentoring-program/loggers"

	"git.epam.com/go-language-global-mentoring-program/pkg/config"
	issue "git.epam.com/go-language-global-mentoring-program/pkg/pb/issue"
	project "git.epam.com/go-language-global-mentoring-program/pkg/pb/project"
	user "git.epam.com/go-language-global-mentoring-program/pkg/pb/user"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Load appropriate env file
	if os.Getenv("RUNNING_IN_DOCKER") == "true" {
		godotenv.Load(".env.docker")
	} else {
		godotenv.Load(".env")
	}

	cfg, err := config.LoadConfig("cmd/server/config.json")
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Config loaded: %+v\n", cfg)

	if err := loggers.Init(); err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}
	defer loggers.Logger.Sync()

	loggers.Logger.Info("Loaded storage backend: " + cfg.StorageBackend)

	loggers.Logger.Info("Starting gRPC server setup...")

	httpLis, err := net.Listen("tcp", cfg.HTTPPort)
	if err != nil {
		loggers.Logger.Fatal("failed to listen on HTTP port", zap.Error(err))
	}

	grpcLis, err := net.Listen("tcp", cfg.GRPCPort)
	if err != nil {
		loggers.Logger.Fatal("failed to listen on gRPC port", zap.Error(err))
	}

	// Establish the gRPC client connection using the new `grpc.NewClient()` method
	conn, err := grpc.NewClient(
		cfg.GRPCHost, // gRPC server address
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		loggers.Logger.Fatal("failed to create gRPC client connection", zap.Error(err))
	}

	// Connect to Postgres if needed
	var db *gorm.DB
	if cfg.StorageBackend == "postgresdb" {
		db = setup.InitPostgresDB(cfg)
	}

	// Select storage implementation based on config
	userRepo, projectRepo, issueRepo := setup.SetupRepositories(cfg, db)

	grpcServer, srv, err := internal.NewGRPCServer(
		user.NewUserServiceClient(conn),
		project.NewProjectServiceClient(conn),
		issue.NewIssueServiceClient(conn),
		userRepo,
		projectRepo,
		issueRepo,
	)
	if err != nil {
		loggers.Logger.Fatal("failed to create gRPC server", zap.Error(err))
	}

	fakedata.InitFakeData(srv)

	mux, err := internal.NewHTTPServer(cfg.GRPCHost)
	if err != nil {
		loggers.Logger.Fatal("failed to create HTTP server", zap.Error(err))
	}
	httpServer := &http.Server{
		Handler: mux,
	}
	// Start servers in goroutines
	go func() {
		loggers.Logger.Info("Starting HTTP server on " + cfg.HTTPPort)
		if err := httpServer.Serve(httpLis); err != nil && err != http.ErrServerClosed {
			loggers.Logger.Fatal("failed to serve HTTP", zap.Error(err))
		}
	}()

	go func() {
		loggers.Logger.Info("Starting gRPC server on " + cfg.GRPCPort)
		if err := grpcServer.Serve(grpcLis); err != nil {
			loggers.Logger.Fatal("failed to serve gRPC", zap.Error(err))
		}
	}()

	// Wait for interrupt signal (Ctrl+C or kill)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit // This blocks until we receive the signal

	loggers.Logger.Info("Shutting down servers gracefully...")

	// gRPC shutdown
	grpcServer.GracefulStop()

	// HTTP shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		loggers.Logger.Error("HTTP server shutdown failed", zap.Error(err))
	} else {
		loggers.Logger.Info("HTTP server shut down successfully")
	}

	loggers.Logger.Info("Servers exited gracefully.")

}
