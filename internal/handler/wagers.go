package handler

import (
	"encoding/json"
	"net/http"

	"assessment-go/internal/response"
)

func HandlePublish(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	err := json.NewEncoder(w).Encode(response.Hello{Message: "Hello World"})
	if err != nil {
		return
	}
}
