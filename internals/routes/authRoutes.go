package routes

import (
	"pratice/internals/handlers"
	"github.com/gorilla/mux"
)

func RegisterAuthRoutes(router *mux.Router) {
	router.HandleFunc("/api/register", handlers.RegisterUser).Methods("POST")
	router.HandleFunc("/api/login", handlers.LoginUser).Methods("POST")
}
