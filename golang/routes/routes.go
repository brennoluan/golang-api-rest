package routes

import (
	"log"
	"net/http"

	"github.com/brennoluan/golang-api-rest/golang/controllers"
	"github.com/brennoluan/golang-api-rest/golang/middlewares"
	"github.com/gorilla/handlers"
	"github.com/gorilla/mux"
)

func HandleRequests() {
	r := mux.NewRouter()
	r.Use(middlewares.ContentTypeMiddleware)
	r.HandleFunc("/", controllers.Home)
	r.HandleFunc("/api/personalitees", controllers.AllPersonalitees).Methods("Get")
	r.HandleFunc("/api/personalitees/{id}", controllers.Personalitee).Methods("Get")
	r.HandleFunc("/api/personalitee", controllers.CreatePersonalitee).Methods("Post")
	r.HandleFunc("/api/personalitee/{id}", controllers.DeletePersonalitee).Methods("Delete")
	r.HandleFunc("/api/personalitee/{id}", controllers.UpdatePersonalitee).Methods("Put")
	log.Fatal(http.ListenAndServe(":8000", handlers.CORS(handlers.AllowedOrigins([]string{"*"}))(r)))
}
