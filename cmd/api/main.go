package main

import (
	"log"
	"net/http"
	"path/filepath"
	"time"

	"whatsmarket/internal/config"
	httphandlers "whatsmarket/internal/handlers/http"
	"whatsmarket/internal/handlers/whatsapp"
	"whatsmarket/internal/repository/memory"
	"whatsmarket/internal/repository/postgres"
	"whatsmarket/internal/router"
	"whatsmarket/internal/service"
	"whatsmarket/internal/store"
	whatsappclient "whatsmarket/pkg/whatsapp"
)

func main() {
	cfg := config.Load()
	var appStore store.Store
	if cfg.StoreDriver == "postgres" {
		migrationsDir := filepath.Join("migrations")
		if err := postgres.RunMigrations(cfg.DatabaseURL, migrationsDir); err != nil {
			log.Fatalf("failed to run migrations: %v", err)
		}
		pgStore, err := postgres.New(cfg.DatabaseURL)
		if err != nil {
			log.Fatalf("failed to connect postgres: %v", err)
		}
		appStore = pgStore
		log.Printf("using postgres store")
	} else {
		appStore = memory.New()
		log.Printf("using memory store")
	}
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
