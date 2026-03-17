package routes

import (
	"log"
	"net/http"

	"github.com/brennoluan/golang-api-rest/controllers"
	"github.com/gorilla/mux"
)

func HandleRequests() {
	r := mux.NewRouter()
	r.HandleFunc("/", controllers.Home)
	r.HandleFunc("/api/personalitees", controllers.AllPersonalitees).Methods("Get")
	r.HandleFunc("/api/personalitees/{id}", controllers.Personalitee).Methods("Get")
	r.HandleFunc("/api/personalitee", controllers.CreatePersonalitee).Methods("Post")
	log.Fatal(http.ListenAndServe(":8000", r))
}
