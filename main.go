package main

import (
	"net/http"
	// "groupie-tracker/api"
	"html/template"

)

func main() {
	artists := api.FetchArtists()
	relations := api.FetchRelations()

	tpl := template.Must(template.ParseGlob("templates/*.html"))

	env := handlers.NewEnv(tpl, artists, relations)

	http.HandleFunc("/", env.IndexHandler)
	http.HandleFunc("/artist", env.ArtistDetailHandler)
	http.HandleFunc("/api/search", env.SearchHandler)

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	fmt.Println("Server running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
