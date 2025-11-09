package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/abnuk/ableton-osc-client/internal/api"
	"github.com/abnuk/ableton-osc-client/internal/osc"
	"github.com/abnuk/ableton-osc-client/internal/state"
	"github.com/abnuk/ableton-osc-client/internal/subscription"
	"github.com/abnuk/ableton-osc-client/internal/sync"
	"github.com/abnuk/ableton-osc-client/internal/websocket"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	godotenv.Load()
	
	// Setup logging
	logLevel := os.Getenv("LOG_LEVEL")
	var level slog.Level
	switch logLevel {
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
	
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
	}))
	slog.SetDefault(logger)
	
	logger.Info("Starting Ableton OSC Client")
	
	// Load configuration
	config := loadConfig()
	logger.Info("Configuration loaded", 
		"oscHost", config.OSCHost,
		"oscSendPort", config.OSCSendPort,
		"oscReceivePort", config.OSCReceivePort,
		"httpPort", config.HTTPPort,
	)
	
	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	
	// Initialize components
	stateManager := state.NewManager()
	logger.Info("State manager initialized")
	
	oscClient := osc.NewClient(
		config.OSCHost,
		config.OSCSendPort,
		config.OSCReceivePort,
		logger,
	)
	
	// Start OSC client
	if err := oscClient.Start(ctx); err != nil {
		logger.Error("Failed to start OSC client", "error", err)
		os.Exit(1)
	}
	logger.Info("OSC client started")
	
	// Get Ableton Live version
	if major, minor, err := oscClient.GetApplicationVersion(); err == nil {
		logger.Info("Connected to Ableton Live", "version", fmt.Sprintf("%d.%d", major, minor))
	}
	
	// Initialize state from Ableton Live
	initializer := sync.NewInitializer(oscClient, stateManager, logger)
	logger.Info("Fetching initial state from Ableton Live...")
	if err := initializer.Initialize(ctx); err != nil {
		logger.Error("Failed to initialize state", "error", err)
		os.Exit(1)
	}
	logger.Info("Initial state fetched successfully")
	
	// Setup subscription manager
	subscriptionManager := subscription.NewManager(oscClient, stateManager, logger)
	subscriptionManager.Start()
	logger.Info("Subscription manager started")
	
	// Setup initial subscriptions
	subscriptionSetup := sync.NewSubscriptionSetup(oscClient, stateManager, logger)
	if err := subscriptionSetup.SetupAllSubscriptions(); err != nil {
		logger.Warn("Failed to setup all subscriptions", "error", err)
	}
	
	// Initialize WebSocket hub
	wsHub := websocket.NewHub(logger)
	go wsHub.Run()
	logger.Info("WebSocket hub started")
	
	// Start WebSocket broadcaster
	broadcaster := websocket.NewBroadcaster(wsHub, stateManager, logger)
	broadcaster.Start()
	logger.Info("WebSocket broadcaster started")
	
	// Initialize REST API server
	apiServer := api.NewServer(stateManager, config.HTTPPort, logger)
	
	// Add WebSocket endpoint to the API server
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		websocket.ServeWS(wsHub, w, r, logger)
	})
	
	// Start REST API server in goroutine
	go func() {
		logger.Info("Starting HTTP server", "port", config.HTTPPort)
		if err := apiServer.Start(); err != nil && err != http.ErrServerClosed {
			logger.Error("HTTP server error", "error", err)
		}
	}()
	
	logger.Info("Ableton OSC Client is running")
	logger.Info("REST API available at", "url", fmt.Sprintf("http://localhost:%s/api", config.HTTPPort))
	logger.Info("WebSocket available at", "url", fmt.Sprintf("ws://localhost:%s/ws", config.HTTPPort))
	
	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan
	
	logger.Info("Shutting down gracefully...")
	
	// Cleanup
	cancel()
	if err := oscClient.Stop(); err != nil {
		logger.Error("Error stopping OSC client", "error", err)
	}
	
	// Give goroutines time to finish
	time.Sleep(1 * time.Second)
	
	logger.Info("Shutdown complete")
}

// Config holds application configuration
type Config struct {
	OSCHost        string
	OSCSendPort    int
	OSCReceivePort int
	HTTPPort       string
}

// loadConfig loads configuration from environment variables
func loadConfig() Config {
	config := Config{
		OSCHost:        getEnv("ABLETON_OSC_HOST", "127.0.0.1"),
		OSCSendPort:    getEnvInt("ABLETON_OSC_SEND_PORT", 11000),
		OSCReceivePort: getEnvInt("ABLETON_OSC_RECEIVE_PORT", 11001),
		HTTPPort:       getEnv("HTTP_PORT", "8080"),
	}
	return config
}

// getEnv gets an environment variable with a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// getEnvInt gets an integer environment variable with a default value
func getEnvInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	
	var intValue int
	if _, err := fmt.Sscanf(value, "%d", &intValue); err != nil {
		return defaultValue
	}
	return intValue
}

