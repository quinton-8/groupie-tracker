package handlers

import (
	"net/http/httptest"
	"strings"
	"testing"

	"groupie-tracker/models"
)

// Example for testing SearchHandler logic
func TestSearchHandler_Filtering(t *testing.T) {
	// Setup environment with mock data
	mockArtists := []models.Artist{
		{Name: "Queen", ID: 1},
		{Name: "The Beatles", ID: 2},
	}
	env := &Env{Artists: mockArtists}

	req := httptest.NewRequest("GET", "/search?q=queen", nil)
	w := httptest.NewRecorder()

	env.SearchHandler(w, req)

	if !strings.Contains(w.Body.String(), "Queen") {
		t.Errorf("expected search results to contain 'Queen', got %s", w.Body.String())
	}
}
