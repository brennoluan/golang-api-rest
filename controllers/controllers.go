package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/brennoluan/golang-api-rest/database"
	"github.com/brennoluan/golang-api-rest/models"
	"github.com/gorilla/mux"
)

func Home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello World")
}

func AllPersonalitees(w http.ResponseWriter, r *http.Request) {
	var p []models.Personalitee
	database.DB.Find(&p)
	json.NewEncoder(w).Encode(p)
}

func Personalitee(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var p models.Personalitee
	result := database.DB.First(&p, id)
	if result.Error == nil {
		json.NewEncoder(w).Encode(p)
		return
	}

	http.Error(w, "Personalitee not found", http.StatusNotFound)
}
