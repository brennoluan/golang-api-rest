package main

import (
	"fmt"

	"github.com/brennoluan/golang-api-rest/database"
	"github.com/brennoluan/golang-api-rest/models"
	"github.com/brennoluan/golang-api-rest/routes"
)

func main() {
	models.Personalitees = []models.Personalitee{
		{Id: 1, Name: "Albert Einstein", History: "Physicist known for the theory of relativity."},
		{Id: 2, Name: "Marie Curie", History: "Pioneer in radioactivity research."},
	}

	database.ConnectWithDatabase()

	fmt.Println("Starting server on port 8000...")
	routes.HandleRequests()
}
