package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/brennoluan/golang-api-rest/golang/database"
	"github.com/brennoluan/golang-api-rest/golang/models"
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

func CreatePersonalitee(w http.ResponseWriter, r *http.Request) {
	var p models.Personalitee
	err := json.NewDecoder(r.Body).Decode(&p)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	result := database.DB.Create(&p)
	if result.Error != nil {
		http.Error(w, "Failed to create personalitee", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(p)
}

func DeletePersonalitee(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var p models.Personalitee
	result := database.DB.Delete(&p, id)
	if result.Error != nil {
		http.Error(w, "Failed to delete personalitee", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func UpdatePersonalitee(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	var p models.Personalitee
	result := database.DB.First(&p, id)
	if result.Error != nil {
		http.Error(w, "Personalitee not found", http.StatusNotFound)
		return
	}

	err := json.NewDecoder(r.Body).Decode(&p)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	database.DB.Save(&p)
	json.NewEncoder(w).Encode(p)
}
