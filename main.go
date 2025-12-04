package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/CharlieGolfX/Netria/internal/config"
	"github.com/CharlieGolfX/Netria/internal/database"
	"github.com/CharlieGolfX/Netria/internal/unifi"
	"github.com/CharlieGolfX/Netria/internal/web"
)

func main() {
	log.Println("Starting Netria - UniFi Monitoring Application")

	// Load configuration
	cfg := config.Load()

	// Validate required configuration
	if cfg.UniFiHost == "" {
		log.Fatal("UNIFI_HOST environment variable is required")
	}
	if cfg.UniFiUsername == "" {
		log.Fatal("UNIFI_USERNAME environment variable is required")
	}
	if cfg.UniFiPassword == "" {
		log.Fatal("UNIFI_PASSWORD environment variable is required")
	}

	// Connect to database
	db, err := database.Connect()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run database migrations
	if err := db.RunMigrations("./migrations"); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Create UniFi client
	unifiClient := unifi.NewClient(
		cfg.UniFiHost,
		cfg.UniFiPort,
		cfg.UniFiUsername,
		cfg.UniFiPassword,
		cfg.UniFiSite,
		cfg.UniFiSkipTLS,
	)

	// Test UniFi connection
	log.Println("Testing UniFi connection...")
	if err := unifiClient.Login(); err != nil {
		log.Fatalf("Failed to connect to UniFi controller: %v", err)
	}
	unifiClient.Logout()
	log.Println("Successfully connected to UniFi controller")

	// Start data collector
	collector := unifi.NewCollector(unifiClient, db, cfg.PollInterval)
	go collector.Start()

	// Start web server
	server := web.NewServer(db)
	
	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Received shutdown signal")
		collector.Stop()
		os.Exit(0)
	}()

	// Start HTTP server (blocks)
	log.Printf("Web interface available at http://localhost:%s", cfg.ServerPort)
	if err := server.Start(cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start web server: %v", err)
	}
}
