package common

import (
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"time"
)

// HealthPath answers 200 once every informer cache synced, and 503 until then
const HealthPath = "/healthz"

const DefaultHealthPort = "8080"

// NewHealthHandler serves HealthPath, healthy once synced reports true
func NewHealthHandler(synced func() bool) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+HealthPath, func(w http.ResponseWriter, _ *http.Request) {
		if !synced() {
			http.Error(w, "informer caches not synced", http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte("ok"))
	})
	return mux
}

// StartHealthServer listens on HEALTH_PORT and serves the health endpoint in the background until the process exits.
// It exits when the port cannot be bound, since the probes would fail anyway.
func StartHealthServer(synced func() bool) {
	port := os.Getenv("HEALTH_PORT")
	if port == "" {
		port = DefaultHealthPort
	}
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("[FATAL] Failed to listen for health checks on port %s.\nERROR:\n%v", port, err)
	}
	server := &http.Server{Handler: NewHealthHandler(synced), ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("[ERROR] The health server stopped.\nERROR:\n%v", err)
		}
	}()
	log.Printf("Serving health checks on port %s at %s.", port, HealthPath)
}
