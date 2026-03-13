package api

import (
	"testing"

	"groupie-tracker/models"
)

func TestFetchJson_Valid(t *testing.T) {
	url := "https://groupietrackers.herokuapp.com/api/artists"
	var artists []models.Artist

	err := FetchJson(url, &artists)
	if err != nil {
		t.Fatalf("expected no error fetching artists, got %v", err)
	}

	if len(artists) == 0 {
		t.Error("expected artists list to be populated")
	}
}

func TestFetchJson_InvalidURL(t *testing.T) {
	url := "http://invalid.url.that.does.not.exist"
	var target interface{}

	err := FetchJson(url, &target)
	if err == nil {
		t.Error("expected error for invalid URL, got nil")
	}
}
