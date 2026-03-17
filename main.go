package main

import (
	"fmt"

	"github.com/brennoluan/golang-api-rest/routes"
)

func main() {
	fmt.Println("Starting server on port 8000...")
	routes.HandleRequests()
}
