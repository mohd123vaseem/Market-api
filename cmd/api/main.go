package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/mohd123vaseem/Market-api/internal/config"
	"github.com/mohd123vaseem/Market-api/internal/db"
	"github.com/mohd123vaseem/Market-api/internal/handlers"
)

func main() {

	cfg := config.MustLoad()
	db, err := db.Connect(cfg.DatabaseUrl)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
    logHandler:=slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelInfo,//debug logs wont be printed, only info and above will be printed
	})
	logger := slog.New(logHandler)
	slog.SetDefault(logger)

	fmt.Println("Connected to database successfully")
	fmt.Printf("Starting server...")

	lh := handlers.NewListingHandler(db,logger)               //dependency injection, passing db to the handler constructor
	
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handlers.Health)    // returns the handler function reference, mux runs it later
	mux.HandleFunc("GET /listings", lh.List)           // returns the handler function reference, mux runs it later
	mux.HandleFunc("DELETE /listings/{id}", lh.Delete) // DeleteListing returns the handler function reference, mux runs it later

	srv := http.Server{ // Server configuration
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	err_srv := srv.ListenAndServe()

	if err_srv != nil {
		log.Fatalf("Server failed : %v", err_srv)
	}
}
