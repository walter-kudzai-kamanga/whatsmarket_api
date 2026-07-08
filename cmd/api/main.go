package main

import (
	"log"
	"net/http"
	"time"

	"whatsmarket/internal/config"
	httphandlers "whatsmarket/internal/handlers/http"
	"whatsmarket/internal/handlers/whatsapp"
	"whatsmarket/internal/repository/memory"
	"whatsmarket/internal/router"
	"whatsmarket/internal/service"
	whatsappclient "whatsmarket/pkg/whatsapp"
)

func main() {
	cfg := config.Load()
	store := memory.New()
	svc := service.New(store)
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
