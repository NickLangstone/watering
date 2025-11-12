package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nicklangstone/watering/internal/api"
	"github.com/nicklangstone/watering/internal/config"
	"github.com/nicklangstone/watering/internal/scheduler"
	"github.com/nicklangstone/watering/internal/storage"
	"github.com/nicklangstone/watering/internal/valve"
	"periph.io/x/host/v3"
)

//go:embed web/dist
var webAssets embed.FS

func main() {
	// Following coding standards: flags only read in main package
	configPath := flag.String("config", "configs/config.yaml", "Path to configuration file")
	flag.Parse()

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Setup logging
	if err := setupLogging(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to setup logging: %v\n", err)
		os.Exit(1)
	}

	slog.Info("starting watering system",
		slog.String("mode", cfg.System.Mode),
		slog.String("version", "1.0.0"))

	// Initialize periph.io for GPIO access (only in production mode)
	if cfg.System.Mode == "production" {
		if _, err := host.Init(); err != nil {
			slog.Error("failed to initialize GPIO host", slog.String("error", err.Error()))
			os.Exit(1)
		}
		slog.Info("GPIO host initialized")
	}

	// Initialize storage
	store, err := storage.New(cfg.System.DBPath)
	if err != nil {
		slog.Error("failed to initialize storage", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer store.Close()

	// Initialize valve manager
	valveManager := valve.NewManager(store)
	if err := valveManager.InitializeValves(cfg); err != nil {
		slog.Error("failed to initialize valves", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// Initialize scheduler
	sched := scheduler.New(valveManager)
	if err := sched.LoadSchedules(cfg); err != nil {
		slog.Error("failed to load schedules", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// Start scheduler
	if err := sched.Start(); err != nil {
		slog.Error("failed to start scheduler", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// Setup HTTP server
	mux := http.NewServeMux()

	// Register API routes
	apiHandler := api.New(valveManager)
	apiHandler.SetConfigPath(*configPath)
	apiHandler.RegisterRoutes(mux)

	// Serve embedded web assets
	webFS, err := fs.Sub(webAssets, "web/dist")
	if err != nil {
		slog.Error("failed to access web assets", slog.String("error", err.Error()))
	} else {
		// Serve static files
		fileServer := http.FileServer(http.FS(webFS))
		mux.Handle("/", fileServer)
		slog.Info("serving embedded web assets")
	}

	// Wrap with logging middleware
	handler := api.LoggingMiddleware(mux)

	// Create HTTP server
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	server := &http.Server{
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Create a TCP listener explicitly on IPv4 to avoid IPv6-only binding
	listener, err := net.Listen("tcp4", addr)
	if err != nil {
		slog.Error("failed to create listener", slog.String("error", err.Error()))
		os.Exit(1)
	}

	// Start server in goroutine
	go func() {
		slog.Info("starting HTTP server", 
			slog.String("address", addr),
			slog.String("network", "tcp4"))
		if err := server.Serve(listener); err != nil && err != http.ErrServerClosed {
			slog.Error("HTTP server error", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	slog.Info("shutting down gracefully...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Stop scheduler
	if err := sched.Stop(); err != nil {
		slog.Error("error stopping scheduler", slog.String("error", err.Error()))
	}

	// Shutdown HTTP server
	if err := server.Shutdown(ctx); err != nil {
		slog.Error("error shutting down HTTP server", slog.String("error", err.Error()))
	}

	// Shutdown valves (close all)
	if err := valveManager.Shutdown(); err != nil {
		slog.Error("error shutting down valves", slog.String("error", err.Error()))
	}

	slog.Info("shutdown complete")
}

// setupLogging configures the slog logger based on configuration.
// Following coding standards: using slog for structured logging.
func setupLogging(cfg *config.Config) error {
	// Parse log level
	var level slog.Level
	switch cfg.System.LogLevel {
	case "debug":
		level = slog.LevelDebug
	case "info":
		level = slog.LevelInfo
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	// Setup handler options
	opts := &slog.HandlerOptions{
		Level:     level,
		AddSource: false,
	}

	var handler slog.Handler

	// Determine output destination
	if cfg.System.LogFile != "" {
		// Log to file
		logFile, err := os.OpenFile(cfg.System.LogFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return fmt.Errorf("failed to open log file: %v", err)
		}

		// Use JSON handler for file logging
		handler = slog.NewJSONHandler(logFile, opts)
	} else {
		// Log to stdout with text handler for development
		if cfg.System.Mode == "development" {
			handler = slog.NewTextHandler(os.Stdout, opts)
		} else {
			handler = slog.NewJSONHandler(os.Stdout, opts)
		}
	}

	// Set as default logger
	slog.SetDefault(slog.New(handler))

	return nil
}

