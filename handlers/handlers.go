package handlers

import (
	"html/template"
	//"groupie-tracker/models"
)

type Env struct {
	Templates *template.Template
	Artists   []models.Artist
	Relations models.IndexRelation
}

func NewEnv(tpl *template.Template, artists []models.Artist, relations models.IndexRelation) *Env {
	return &Env{
		Templates: tpl,
		Artists:   artists,
		Relations: relations,
	}
}
