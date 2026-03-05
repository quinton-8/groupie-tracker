package handlers

import (
	"encoding/json"
	"net/http"
	"strings"
)

func (e *Env) SearchHandler(w http.ResponseWriter, r *http.Request) {
	query := strings.ToLower(r. URL.Query().Get("q"))

	var results []interface{}

	if query != "" {
		for _, artist := range e.Artists {
			if strings.Contains(strings.ToLower(artist.Name), query) {
				results = append(results, artist)
			}
		}
	}
    // Set header so the browser knows this is JSON, not HTML
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}
