package handlers

import (
	"database/sql"
	"encoding/json"
	"log"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
)

type listing struct { //Constructor pattern ,private stuct to hold the listing data
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Price       int64  `json:"price"`
	City        string `json:"city"`
	CreatedAt   string `json:"created_at"`
}

type ListingHandler struct { // holds the dependencies shared by all listing handlers, so main passes db once
	db *sql.DB
}

func NewListingHandler(db *sql.DB) *ListingHandler { //
	return &ListingHandler{db: db}
}

func (lh *ListingHandler) List(w http.ResponseWriter, r *http.Request) {

	//request scoped context
	ctx := r.Context()
	rows, err := lh.db.QueryContext(ctx, //now when client disconnects, the query will be canceled and resources freed up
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

	listings := []listing{}

	for rows.Next() {
		l := listing{}
		err_scan := rows.Scan(&l.ID, &l.Title, &l.Description, &l.Price, &l.City, &l.CreatedAt)
		if err_scan != nil {
			log.Printf("Error scanning listing row: %v", err_scan)
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		listings = append(listings, l)
	}

	if err := rows.Err(); err != nil { // after the loop: did it stop early because of an error?
		log.Printf("Error reading listing rows: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(listings) // write the listings as response

}

func (lh *ListingHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// Implementation for deleting a listing

	//request scoped context
	ctx := r.Context()

	id := r.PathValue("id") // Get the listing ID from the path parameters

	if _, err := uuid.Parse(id); err != nil {
		http.Error(w, "invalid listing ID", http.StatusBadRequest)
		return
	}

	result, err := lh.db.ExecContext(ctx, `DELETE FROM listing WHERE id = $1`, id)
	if err != nil {
		// log.Printf("Error deleting listing: %v", err)
		slog.Error("delete failed,", "listing_id", id, "error", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	n, err := result.RowsAffected()
	if err != nil {
		log.Printf("Error checking deleted rows: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if n == 0 {
		http.Error(w, "listing not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Listing with ID " + id + " deleted successfully"})
}
