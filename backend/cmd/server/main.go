// Command server boots the Thai Personal Income Tax & Expense Tracker API.
package main

import (
	"log"
	"net/http"
	"strings"
	"time"

	"thaitax-backend/internal/config"
	"thaitax-backend/internal/db"
	"thaitax-backend/internal/handlers"
	"thaitax-backend/internal/ocr"
)

func main() {
	cfg := config.Load()

	conn, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer conn.Close()
	log.Println("connected to PostgreSQL")

	ocrProvider := ocr.NewProvider(cfg.OCRProvider, cfg.GoogleVisionKey)

	router := handlers.NewRouter(handlers.RouterConfig{
		DB:             conn,
		JWTSecret:      cfg.JWTSecret,
		AllowedOrigins: strings.Split(cfg.AllowedOrigins, ","),
		OCRProvider:    ocrProvider,
		UploadDir:      cfg.UploadDir,
	})

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("server listening on :%s (env=%s, ocr=%s)", cfg.Port, cfg.Environment, cfg.OCRProvider)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
