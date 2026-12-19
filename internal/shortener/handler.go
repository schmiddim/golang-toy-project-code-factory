package shortener

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
)

const maxBodyBytes = 16 << 10

type createRequest struct {
	URL string `json:"url"`
}

type createResponse struct {
	Code string `json:"code"`
}

type linkResponse struct {
	Code string `json:"code"`
	URL  string `json:"url"`
}

// NewHandler returns the HTTP API backed by store.
func NewHandler(store *Store) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("POST /links", func(w http.ResponseWriter, r *http.Request) {
		var req createRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&req); err != nil {
			http.Error(w, "invalid JSON body", http.StatusBadRequest)
			return
		}
		code, err := store.Add(req.URL)
		if errors.Is(err, ErrInvalidURL) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(createResponse{Code: code}); err != nil {
			log.Printf("write response: %v", err)
		}
	})

	mux.HandleFunc("GET /links/{code}", func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("code")
		target, err := store.Lookup(code)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(linkResponse{Code: code, URL: target}); err != nil {
			log.Printf("write response: %v", err)
		}
	})

	mux.HandleFunc("GET /{code}", func(w http.ResponseWriter, r *http.Request) {
		target, err := store.Lookup(r.PathValue("code"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, target, http.StatusFound)
	})

	return mux
}
