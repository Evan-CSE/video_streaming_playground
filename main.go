package main

import (
	"context"
	"log/slog"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"video_streaming/config"
	"video_streaming/controller"
	"video_streaming/infrastructure"
	"video_streaming/logger"
	"video_streaming/repository"
	"video_streaming/routes"
	"video_streaming/service"
	"video_streaming/worker"

	"github.com/gin-gonic/gin"
)

func setupInfrastructure(cfg *config.Config) (*infrastructure.Infrastructure, error) {
	db, err := infrastructure.NewDatabase(cfg.Mysql)
	if err != nil {
		return nil, err
	}

	minioClient, err := infrastructure.NewMinioClient(cfg.Minio)
	if err != nil {
		return nil, err
	}

	rabbitMQ, err := infrastructure.NewRabbitMQClient(cfg.RabbitMQ)
	if err != nil {
		return nil, err
	}

	return &infrastructure.Infrastructure{
		DB:          db,
		MinioClient: minioClient,
		RabbitMQ:    rabbitMQ,
	}, nil
}

func setupCore(cfg *config.Config, infra *infrastructure.Infrastructure) (*worker.Worker, *gin.Engine) {
	// Setup Repositories
	videoRepo := repository.NewVideoRepository(infra.DB)

	// Setup Services
	videoService := service.NewVideoService(infra.MinioClient, infra.RabbitMQ, *cfg, videoRepo)

	// Setup Worker
	worker := worker.NewWorker(infra.MinioClient, infra.RabbitMQ, videoRepo, *cfg)

	// Setup Controller & Routes
	videoController := controller.NewVideoController(videoService)
	router := routes.SetupRoutes(videoController)

	return worker, router
}

func main() {
	// 1. Load Config
	cfg, err := config.LoadConfig("config/config.json")
	if err != nil {
		panic(err)
	}

	logger.SetupLogger(cfg)

	// 2. Setup Infrastructure
	infra, err := setupInfrastructure(cfg)
	if err != nil {
		panic(err)
	}
	defer infra.RabbitMQ.Close()

	// 3. Setup Core Components
	worker, router := setupCore(cfg, infra)

	// 4. Start Worker with context for graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	worker.Start(ctx)

	// 5. Start HTTP Server
	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
	}

	// Initializing the server in a goroutine so that
	// it won't block the graceful shutdown handling below
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("listen failed", "error", err)
		}
	}()

	// Listen for the interrupt signal.
	<-ctx.Done()

	// Restore default behavior on the interrupt signal and notify user of shutdown.
	stop()
	slog.Info("shutting down gracefully, press Ctrl+C again to force")

	// The context is used to inform the server it has 5 seconds to finish
	// the request it is currently handling
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
	}

	slog.Info("Server exiting")
}
