package httpapi

import (
	"encoding/json"
	"net/http"
)

// NewRouter returns the setup-only HTTP router.
// Business routes are deliberately not wired yet; see ../../README.md.
func NewRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"status":  "ok",
			"service": "voxy-backend",
			"phase":   "setup",
		})
	})
	return mux
}
