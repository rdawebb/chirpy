package main

import (
	"log"
	"net/http"
	"sync/atomic"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

const rootDir = "."
const port = "8080"

func main() {
	mux := http.NewServeMux()
	cfg := &apiConfig{}

	appHandler := http.StripPrefix("/app", http.FileServer(http.Dir(rootDir)))

	mux.Handle("/app/", cfg.middlewareMetricsInc(appHandler))

	mux.HandleFunc("GET /api/healthz", readinessHandler)
	mux.HandleFunc("POST /api/validate_chirp", validateHandler)

	mux.HandleFunc("GET /admin/metrics", cfg.hitsCount)
	mux.HandleFunc("POST /admin/reset", cfg.resetHitsCount)

	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}
	log.Fatal(server.ListenAndServe())
}
