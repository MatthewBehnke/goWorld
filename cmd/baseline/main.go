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

	"goBaseline/internal/service"

	"github.com/go-chi/httplog/v3"
	"github.com/go-chi/traceid"
	"github.com/golang-cz/devslog"
)

func logHandler(isLocalhost bool, handlerOpts *slog.HandlerOptions) slog.Handler {
	if isLocalhost {
		// Pretty logs for localhost development.
		return devslog.NewHandler(os.Stdout, &devslog.Options{
			SortKeys:           true,
			MaxErrorStackTrace: 5,
			MaxSlicePrintSize:  20,
			HandlerOptions:     handlerOpts,
		})
	}

	// JSON logs for production with "traceId".
	return traceid.LogHandler(
		slog.NewJSONHandler(os.Stdout, handlerOpts),
	)
}

func main() {
	isLocalhost := os.Getenv("ENV") == "localhost"

	logFormat := httplog.SchemaOTEL.Concise(isLocalhost)

	logger := slog.New(logHandler(isLocalhost, &slog.HandlerOptions{
		AddSource:   !isLocalhost,
		ReplaceAttr: logFormat.ReplaceAttr,
	}))

	if !isLocalhost {
		logger = logger.With(
			slog.String("app", "example-app"),
			slog.String("version", "v1.0.0-a1fa420"),
			slog.String("env", "production"),
		)
	}

	// Set as a default logger for both slog and log.
	slog.SetDefault(logger)
	slog.SetLogLoggerLevel(slog.LevelError)

	ctx := context.Background()

	// The HTTP Server
	server := &http.Server{Addr: "0.0.0.0:3333", Handler: service.Service(logger, logFormat)}

	// Create context that listens for the interrupt signal
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Run server in the background
	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("Server failed to start: %v", err)
		}
	}()

	// Listen for the interrupt signal
	<-ctx.Done()

	// 1. Message prints immediately when SIGTERM/SIGINT is caught
	logger.Info("SIGTERM/SIGINT received and waiting for any requests to finish before shutting down")

	// Create shutdown context with 30-second timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 2. Trigger graceful shutdown and handle the timeout error here
	if err := server.Shutdown(shutdownCtx); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			logger.Warn("Shutdown timed out! Some requests were forced to terminate.")
		} else {
			logger.Error("Server shutdown failed: %v", err)
		}
	}
}
