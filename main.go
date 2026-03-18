package main

import (
	"fmt"

	"github.com/brennoluan/golang-api-rest/database"
	"github.com/brennoluan/golang-api-rest/routes"
)

func main() {
	database.ConnectWithDatabase()

	fmt.Println("Starting server on port 8000...")
	routes.HandleRequests()
}
