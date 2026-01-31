package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"itk-task/internal/app"
	"itk-task/internal/config"
	"itk-task/internal/db"
	"itk-task/internal/http/middleware"
	"itk-task/internal/http/router"
	"itk-task/internal/logger"

	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.NewConfig("config.env")
	logger.MustInit(cfg.Env)
	logger.Info("Starting application...")

	if err := db.Connect(cfg); err != nil {
		logger.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := db.Close(); err != nil {
			logger.Error("Error closing database connection", "error", err)
		}
	}()

	app := app.NewApp(cfg, db.GetDB())

	e := gin.New()
	e.Use(
		requestid.New(),
		gin.Recovery(),
		middleware.RequestLoggerMiddleware(),
		middleware.CorsMiddleware(
			cfg.Cors.Origin,
			cfg.Cors.Credintails,
			cfg.Cors.Headers,
			cfg.Cors.Methods,
		),
	)

	router.RegisterHandlers(e, app, cfg)

	srv := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: e,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("Error", "error", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown: ", "error", err)
		return
	}

	logger.Info("Server exited gracefully")
}
