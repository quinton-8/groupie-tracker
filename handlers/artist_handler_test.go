package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Test GetArtists endpoint (GET /artists)
func TestGetArtists(t *testing.T) {
	req := httptest.NewRequest("GET", "/artists", nil)
	w := httptest.NewRecorder()

	GetArtists(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	contentType := w.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("expected Content-Type application/json, got %s", contentType)
	}
}

// Test GetArtistById with a valid ID (GET /artists/1)
func TestGetArtistById_Valid(t *testing.T) {
	req := httptest.NewRequest("GET", "/artists/1", nil)
	w := httptest.NewRecorder()

	GetArtistById(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200 for valid ID, got %d", w.Code)
	}
}

// // Test GetArtistById with an invalid ID (GET /artists/9999)
// func TestGetArtistById_NotFound(t *testing.T) {
// 	req := httptest.NewRequest("GET", "/artists/9999", nil)
// 	w := httptest.NewRecorder()

// 	GetArtistById(w, req)

// 	// Since the external API might return a 404 or your handler handles missing IDs
// 	if w.Code != http.StatusNotFound {
// 		t.Errorf("expected status 404 for non-existent artist, got %d", w.Code)
// 	}
// }
