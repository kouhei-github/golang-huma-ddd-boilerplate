package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"your-girlfriend-golang/internal/di"
)

func main() {
	container := di.NewContainer()

	router := di.SetupRouter(container)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	server := &http.Server{
		Addr:           ":" + port,
		Handler:        router,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		IdleTimeout:    120 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("[Initialize]: Server starting on port %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("[Error]: Server error: %v", err)
		}
	}()

	sig := <-quit
	log.Printf("[Shutdown]: Received signal: %v", sig)
	log.Println("[Shutdown]: Server is shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("[Error]: Server forced to shutdown: %v", err)
	} else {
		log.Println("[Shutdown]: Server shutdown completed gracefully")
	}

	if err := container.Close(); err != nil {
		log.Printf("[Error]: Failed to close container resources: %v", err)
	}

	log.Println("[Shutdown]: Application exited properly")
}
