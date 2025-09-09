package routes

import (
	"pratice/internals/handlers"

	"github.com/gorilla/mux"
)

func RegisterTeacherRoutes(router *mux.Router) {
	router.HandleFunc("/api/teachers/get", handlers.GetTeacher).Methods("GET")
	router.HandleFunc("/api/teachers/create", handlers.CreateStudent).Methods("POST")
	router.HandleFunc("/api/teachers/{id}/get", handlers.GetById).Methods("GET")
}