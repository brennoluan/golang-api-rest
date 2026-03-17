package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/brennoluan/golang-api-rest/models"
)

func Home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello World")
}

func AllPersonalitees(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(models.Personalitees)
}
