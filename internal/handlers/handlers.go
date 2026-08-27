package handlers

import (
	"RestAPI/internal/database"
	"encoding/json"
	"net/http"
)

type Handler struct {
	store *database.Task
}

func NewHandler(store *database.Task) *Handler {
	return &Handler{
		store: store,
	}
}

func ResponseWithJson(w http.ResponseWriter, statusCode int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(payload)
}

func ResponseWithError(w http.ResponseWriter, statusCode int, err error) {
	ResponseWithJson(w, statusCode, map[string]string{"error": err.Error()})
}
