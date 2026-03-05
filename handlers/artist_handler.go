package handlers

import (
	"net/http"
	"strconv"
)

func (e *Env) IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		e.ErrorHandler(w, r, http.StatusNotFound)
		return
	}

	if r.Method != http.MethodGet {
		e.ErrorHandler(w, r, http.StatusMethodNotAllowed)
		return
	}

	err := e.Templates.ExecuteTemplate(w, "layout.html", e.Artists)
	if err != nil {
		e.ErrorHandler(w, r, http.StatusInternalServerError)
	}
}

func (e *Env) ArtistDetailHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")

	id, err := strconv.Atoi(idStr)
	if err != nil || id < 1 || id > len(e.Artists) {
		e.ErrorHandler(w, r, http.StatusNotFound)
		return
	}

	artistData := e.Artists[id-1]
	relationData := e.Relations.Index[id-1]

	data := struct {
		Artist interface{}
		Relation interface{}
	}{
		Artist: artistData,
		Relation: relationData,
	}

	err = e.Templates.ExecuteTemplate(w, "artist.html", data)
	if err != nil {
		e.ErrorHandler(w, r, http.StatusInternalServerError)
	}
}
