package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kosamrv-ux/shortn/internal/config"
	"github.com/kosamrv-ux/shortn/internal/httpapi"
	"github.com/kosamrv-ux/shortn/internal/shorten"
	"github.com/kosamrv-ux/shortn/internal/storage"
)

func main() {
	cfg := config.Load()

	db, err := storage.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	svc := shorten.NewService(storage.NewGormStore(db))
	handler := httpapi.NewHandler(svc, cfg.BaseURL)

	srv := &http.Server{
		Addr:         cfg.Addr,
		Handler:      httpapi.NewRouter(handler),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Run the server until an interrupt, then shut down gracefully.
	go func() {
		log.Printf("shortn listening on %s", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
	log.Println("shortn stopped")
}
