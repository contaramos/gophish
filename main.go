package main

import (
	"context"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"product-crud/config"
	"product-crud/controllers"
	"product-crud/models"
	log "github.com/sirupsen/logrus"
)

const (
	defaultConfigPath = "./config.json"
	versionFile       = "./VERSION"
)

func main() {
	// Load version
	version := loadVersion()
	config.Version = version

	log.WithField("version", version).Info("Starting Product CRUD API")

	// Load configuration
	conf, err := config.LoadConfig(defaultConfigPath)
	if err != nil {
		log.WithError(err).Fatal("Failed to load configuration")
	}

	// Setup logging
	setupLogging(conf.Logging)

	// Initialize models and database
	log.Info("Initializing database and models...")
	if err := models.Setup(conf); err != nil {
		log.WithError(err).Fatal("Failed to setup models")
	}

	// Create HTTP server
	server := controllers.NewServer(conf.AdminConf)

	// Setup static file serving
	setupStaticFiles(server)

	// Start server in a goroutine
	go func() {
		log.WithFields(log.Fields{
			"address": conf.AdminConf.ListenURL,
			"tls":     conf.AdminConf.UseTLS,
		}).Info("Starting HTTP server")
		server.Start()
	}()

	// Setup graceful shutdown
	setupGracefulShutdown(server)
}

// loadVersion loads the version from VERSION file
func loadVersion() string {
	if version, err := ioutil.ReadFile(versionFile); err == nil {
		return string(version)
	}
	return "dev"
}

// setupLogging configures the logging system
func setupLogging(logConfig config.Logging) {
	// Set log level
	switch logConfig.Level {
	case "debug":
		log.SetLevel(log.DebugLevel)
	case "info":
		log.SetLevel(log.InfoLevel)
	case "warn":
		log.SetLevel(log.WarnLevel)
	case "error":
		log.SetLevel(log.ErrorLevel)
	default:
		log.SetLevel(log.InfoLevel)
	}

	// Set log format
	log.SetFormatter(&log.TextFormatter{
		FullTimestamp: true,
		ForceColors:   true,
	})

	// Setup log file if specified
	if logConfig.Filename != "" {
		// Create logs directory if it doesn't exist
		logDir := filepath.Dir(logConfig.Filename)
		if err := os.MkdirAll(logDir, 0755); err != nil {
			log.WithError(err).Warn("Failed to create log directory")
		} else {
			// Open log file
			logFile, err := os.OpenFile(logConfig.Filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
			if err != nil {
				log.WithError(err).Warn("Failed to open log file")
			} else {
				log.SetOutput(logFile)
				log.Info("Logging to file: " + logConfig.Filename)
			}
		}
	}

	log.WithField("level", log.GetLevel().String()).Info("Logging configured")
}

// setupStaticFiles configures static file serving
func setupStaticFiles(server *controllers.Server) {
	// This would need to be implemented in the server struct
	// For now, we'll add a note that static files should be served
	log.Info("Static files should be served from /static and /templates directories")
}

// setupGracefulShutdown handles graceful shutdown of the application
func setupGracefulShutdown(server *controllers.Server) {
	// Create a channel to receive OS signals
	signalChan := make(chan os.Signal, 1)
	
	// Register the channel to receive specific signals
	signal.Notify(signalChan, 
		syscall.SIGINT,  // Ctrl+C
		syscall.SIGTERM, // Termination signal
		syscall.SIGQUIT, // Quit signal
	)

	// Block until we receive a signal
	sig := <-signalChan
	log.WithField("signal", sig.String()).Info("Received shutdown signal")

	// Create a context with timeout for graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	log.Info("Initiating graceful shutdown...")

	// Shutdown the HTTP server
	server.Shutdown()

	// Close database connections
	// This would be handled by the models package
	log.Info("Closing database connections...")

	// Wait for shutdown to complete or timeout
	select {
	case <-ctx.Done():
		if ctx.Err() == context.DeadlineExceeded {
			log.Error("Shutdown timeout exceeded, forcing exit")
		}
	default:
		log.Info("Graceful shutdown completed")
	}

	log.Info("Application stopped")
	os.Exit(0)
}

// healthCheck provides a simple health check endpoint
func healthCheck() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		
		response := fmt.Sprintf(`{
			"status": "ok",
			"timestamp": "%s",
			"service": "product-crud",
			"version": "%s"
		}`, time.Now().UTC().Format(time.RFC3339), config.Version)
		
		w.Write([]byte(response))
	}
}