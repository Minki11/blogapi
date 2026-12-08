package handlers

import (
	"encoding/json"
	"net/http"
)

type ErrorHTTP struct {
	Error string `json:"error"`
}

func WriteError(w http.ResponseWriter, comment string, errCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(errCode)
	res := &ErrorHTTP{Error: comment}
	if err := json.NewEncoder(w).Encode(res); err != nil {
		http.Error(w, "Error writeError", http.StatusInternalServerError)
		return
	}
}

func NotFoundHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{
		"Error": "page not found",
		"Path":  r.URL.Path,
	})
}
