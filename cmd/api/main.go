package main

import (
	"log"
	"net/http"
	"time"

	"github.com/mohd123vaseem/Market-api/internal/config"
)

func main() {

	cfg := config.MustLoad()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json") // order matters, set header before writing status code and response body
		w.WriteHeader(http.StatusOK)                       // bcoz WriteHeader flushes headers ,that is why we set header before writing status code

		w.Write([]byte(`{"status": "server is healthy"}`))
	})

	srv := http.Server{ // Server configuration
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	err := srv.ListenAndServe()

	if err != nil {
		log.Fatalf("Server failed : %v", err)
	}
}
