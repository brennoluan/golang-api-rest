package main

import (
	"fmt"

	"github.com/brennoluan/golang-api-rest/models"
	"github.com/brennoluan/golang-api-rest/routes"
)

func main() {
	models.Personalitees = []models.Personalitee{
		{Name: "Albert Einstein", History: "Physicist known for the theory of relativity."},
		{Name: "Marie Curie", History: "Pioneer in radioactivity research."},
	}

	fmt.Println("Starting server on port 8000...")
	routes.HandleRequests()
}
