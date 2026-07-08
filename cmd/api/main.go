package main

import (
	"log"
	"net/http"
	"path/filepath"
	"time"

	"whatsmarket/internal/config"
	httphandlers "whatsmarket/internal/handlers/http"
	"whatsmarket/internal/handlers/whatsapp"
	"whatsmarket/internal/repository/postgres"
	"whatsmarket/internal/router"
	"whatsmarket/internal/service"
	whatsappclient "whatsmarket/pkg/whatsapp"
)

func main() {
	cfg := config.Load()
	if cfg.StoreDriver != "postgres" {
		log.Fatal("STORE_DRIVER must be set to 'postgres' for production-safe persistence")
	}

	migrationsDir := filepath.Join("migrations")
	if err := postgres.RunMigrations(cfg.DatabaseURL, migrationsDir); err != nil {
		log.Fatalf("failed to run migrations: %v", err)
	}
	appStore, err := postgres.New(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect postgres: %v", err)
	}
	log.Printf("using postgres store")
	appStore.Seed()

	svc := service.New(appStore, cfg.JWTSecret)
	waClient := whatsappclient.NewClient(cfg.WhatsAppAccessToken, cfg.WhatsAppPhoneNumberID, cfg.WhatsAppGraphAPIVersion)
	wh := whatsapp.New(cfg.WhatsAppVerifyToken, svc, waClient)
	hh := httphandlers.New(svc)
	r := router.New(hh, wh)

	// Change this line to listen on all interfaces
	srv := &http.Server{
		Addr:              "0.0.0.0:" + cfg.Port, // Changed from ":" + cfg.Port
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("server starting on 0.0.0.0:%s (accessible from your network)", cfg.Port)
	log.Fatal(srv.ListenAndServe())
}
