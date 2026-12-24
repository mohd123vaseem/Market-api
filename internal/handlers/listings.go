package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
)

func ListListings(db *sql.DB) http.HandlerFunc { //ListListings returns a handler function reference that lists all listings from the database
	return func(w http.ResponseWriter, r *http.Request) {

		rows, err := db.Query(
			`SELECT Id, title, description, price, city, created_at 
		     FROM listings 
		     ORDER BY created_at DESC 
		     LIMIT 100`)
		if err != nil {
			log.Printf("Error querying listings: %v", err)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		type listing struct { //private stuct to hold the listing data
			ID          string `json:"id"` 
			Title       string `json:"title"`
			Description string `json:"description"`
			Price       int64  `json:"price"`
			City        string `json:"city"`
			CreatedAt   string `json:"created_at"`
		}

		listings := []listing{}

		for rows.Next() {

			if err := rows.Err(); err != nil {
				log.Printf("Error reading listing rows: %v", err)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}

			l := listing{}
			err_scan := rows.Scan(&l.ID, &l.Title, &l.Description, &l.Price, &l.City, &l.CreatedAt)
			if err_scan != nil {
				log.Printf("Error scanning listing row: %v", err_scan)
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
			listings = append(listings, l)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(listings) // write the listings as response

	}
}
