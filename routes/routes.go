package routes

import (
	"log"
	"net/http"

	"github.com/brennoluan/golang-api-rest/controllers"
)

func HandleRequests() {
	http.HandleFunc("/", controllers.Home)
	http.HandleFunc("/api/personalitees", controllers.AllPersonalitees)
	log.Fatal(http.ListenAndServe(":8000", nil))
}
