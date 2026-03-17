package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/brennoluan/golang-api-rest/models"
	"github.com/gorilla/mux"
)

func Home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello World")
}

func AllPersonalitees(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(models.Personalitees)
}

func Personalitee(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	for _, personalitee := range models.Personalitees {
		if fmt.Sprintf("%d", personalitee.Id) == id {
			json.NewEncoder(w).Encode(personalitee)
			return
		}
	}

	http.Error(w, "Personalitee not found", http.StatusNotFound)
}
