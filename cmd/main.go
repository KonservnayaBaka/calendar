package main

import (
	"calendar/internal/config"
	"calendar/internal/http/handler/eventHandler"
	"calendar/internal/http/middleware"
	"calendar/internal/http/routes"
	"calendar/internal/lib/logger"
	_map "calendar/internal/repository/map"
	"calendar/internal/service"
	"context"
	"fmt"
	"github.com/gin-gonic/gin"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	cfg := config.MustLoad()

	//initContext := context.Background()

	repo := _map.NewEventRepo()

	log := logger.SetupLogger(cfg.App.Level)

	svc := service.NewEventService(repo, log)

	handler := eventHandler.NewEventHandler(*svc, log)

	r := gin.Default()
	r.Use(middleware.Logger(log))

	r.Use(func(c *gin.Context) {
		start := time.Now()
		c.Next()
		duration := time.Since(start)
		log.Info("request handled",
			slog.String("method", c.Request.Method),
			slog.String("url", c.Request.URL.String()),
			slog.Duration("duration", duration),
		)
	})

	routes.InitRoutes(r, *handler)

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Server.Port),
		Handler: r,
	}

	var wg sync.WaitGroup
	wg.Add(1)

	_, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		defer wg.Done()
		log.Info("Listening and serving HTTP on ", slog.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("Server failed", slog.String("error", err.Error()))
			cancel()
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Info("Shutdown Server ...")

	cancel()
	wg.Wait()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("Server forced to shutdown", slog.String("error", err.Error()))
	} else {
		log.Info("Server exiting with graceful shutdown")
	}
}
