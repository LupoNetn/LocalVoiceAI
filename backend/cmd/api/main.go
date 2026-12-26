package main

import (
	"log"
	"net/http"
	"time"

	"github.com/ifemafia/voxy/backend/internal/config"
	"github.com/ifemafia/voxy/backend/internal/httpapi"
)

func main() {
	cfg := config.Load()
	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpapi.NewRouter(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("voxy backend setup server listening on :%s", cfg.Port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
