package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/pavelanni/geekhouse-mcp/internal/config"
	"github.com/pavelanni/geekhouse-mcp/internal/mcp"
)

// Version information - set via ldflags at build time
var (
	Version   = "dev"
	Commit    = "unknown"
	BuildDate = "unknown"
)

func main() {
	// Parse command line flags
	configPath := flag.String("config", "config.yaml", "Path to configuration file")
	showVersion := flag.Bool("version", false, "Show version information and exit")
	flag.Parse()

	// Handle --version flag
	if *showVersion {
		fmt.Println(versionInfo())
		os.Exit(0)
	}

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	logger := initLogger(cfg)

	logger.Info("Starting Geekhouse IoT MCP Server",
		slog.String("version", Version),
		slog.String("commit", Commit),
		slog.String("build_date", BuildDate),
		slog.String("config", *configPath),
	)

	// Create context that listens for interrupt signals
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		sig := <-sigChan
		logger.Info("Received shutdown signal", slog.String("signal", sig.String()))
		cancel()
	}()

	// Initialize MCP server
	server, err := mcp.NewServer(cfg, logger)
	if err != nil {
		logger.Error("Failed to create MCP server", slog.Any("error", err))
		os.Exit(1)
	}

	// Run the server
	logger.Info("MCP server starting")
	if err := server.Run(ctx); err != nil {
		logger.Error("MCP server failed", slog.Any("error", err))
		os.Exit(1)
	}

	logger.Info("MCP server shutdown complete")
}

func initLogger(cfg *config.Config) *slog.Logger {
	// Parse log level
	var level slog.Level
	switch cfg.Logging.Level {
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

	// Create handler based on format
	var handler slog.Handler
	opts := &slog.HandlerOptions{Level: level}

	if cfg.Logging.Format == "json" {
		handler = slog.NewJSONHandler(os.Stderr, opts)
	} else {
		handler = slog.NewTextHandler(os.Stderr, opts)
	}

	return slog.New(handler)
}

// versionInfo returns formatted version information
func versionInfo() string {
	return fmt.Sprintf("Geekhouse IoT MCP Server\nVersion:    %s\nCommit:     %s\nBuild Date: %s",
		Version, Commit, BuildDate)
}
