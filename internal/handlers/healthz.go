package handlers

import "net/http"

func Health(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json") // order matters, set header before writing status code and response body
		w.WriteHeader(http.StatusOK)                       // bcoz WriteHeader flushes headers ,that is why we set header before writing status code

		w.Write([]byte(`{"status": "server is healthy"}`))
	}