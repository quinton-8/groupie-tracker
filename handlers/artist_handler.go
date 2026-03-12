package handlers

import (
	"encoding/json"
	"fmt"
	"groupie-tracker/api"
	"groupie-tracker/models"
	"net/http"
	"strings"
	"time"
)

func GetArtists(w http.ResponseWriter, r *http.Request) {
	url := "https://groupietrackers.herokuapp.com/api/artists"

	var artists []models.Artist
	if err := api.FetchJson(url, &artists); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(artists)
}

func GetArtistById(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/artists/")
	start := time.Now()
	fmt.Println(r.URL.Path)
	url := "https://groupietrackers.herokuapp.com/api/artists/" + id
	var a models.Artist
	if err := api.FetchJson(url, &a); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	makeChan := make(chan bool)
	var rel models.Relation
	var loc models.Locations
	var dates models.Dates

	go func() {
		api.FetchJson(a.RelationsURL, &rel)
		makeChan <- true
	}()

	go func() {
		api.FetchJson(a.LocationsURL, &loc)
		makeChan <- true
	}()

	go func() {
		api.FetchJson(a.DatesURL, &dates)
		makeChan <- true
	}()

	<-makeChan
	<-makeChan
	<-makeChan

	full := models.FullArtist{
		ID:             a.ID,
		Name:           a.Name,
		Image:          a.Image,
		Members:        a.Members,
		CreationDate:   a.CreationDate,
		FirstAlbum:     a.FirstAlbum,
		Locations:      loc.Locations,
		Dates:          dates.Dates,
		DatesLocations: rel.DatesLocations,
	}
	fmt.Println("time taken: ", time.Since(start))
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(full)
	fmt.Println(dates, rel)
	return

	http.Error(w, "Artist not found", http.StatusNotFound)
}
