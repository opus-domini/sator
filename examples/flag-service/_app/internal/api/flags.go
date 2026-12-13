package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"example.com/flag-service/internal/flags"
)

// RegisterFlags adds a lookup route before the server starts.
func (s *Server) RegisterFlags(reader flags.Reader, now func() time.Time) {
	s.mux.HandleFunc("GET /api/v1/flags/{key}", func(w http.ResponseWriter, r *http.Request) {
		active, err := flags.Evaluate(r.Context(), reader, r.PathValue("key"), now())
		if errors.Is(err, flags.ErrNotFound) {
			http.Error(w, "flag not found", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, "lookup failed", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]bool{"active": active})
	})
}
