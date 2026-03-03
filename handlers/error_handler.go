package handlers

import (
	"net/http"
)

type ErrorData struct {
	StatusCode int
	Message string
}

func (e *Env) ErrorHandler(w http.ResponseWriter, r *http.Request, status int) {
	w.WriteHeader(status)

	data := ErrorData{
		StatusCode: status,
		Message: http.StatusText(status),
	}

	err := e.Templates.ExecuteTemplate(w, "error.html", data)
	if err != nil {
		http.Error(w, "Critical Error: Error template missing", http.StatusInternalServerError)
	}
}
