package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"groupie-tracker/models"
)

const BaseURL = "https://groupietrackers.herokuapp.com/api"

func FetchAllData() ([]models.Artist, models.IndexRelation, error) {
	var artists []models.Artist
	var relations models.IndexRelation

	err := getJSON(BaseURL+"/artists", &artists)
	if err != nil {
		return nil, models.IndexRelation{}, fmt.Errorf("error fetching arstists: %v", err)
	}

	err = getJSON(BaseURL+"/relation", &relations)
	if err != nil {
		return nil, models.IndexRelation{}, fmt.Errorf("error fetching relations: %v", err)
	}

	return artists, relations, nil
}

func getJSON(url string, target interface{}) error {
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to fetch from %s: status %d", url, resp.StatusCode)
	}

	return json.NewDecoder(resp.Body).Decode(target)
}
