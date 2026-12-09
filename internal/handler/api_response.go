package handler

import (
	"encoding/json"
	"net/http"
)

func apiWriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func apiWriteError(w http.ResponseWriter, status int, message string) {
	apiWriteJSON(w, status, map[string]string{"error": message})
}