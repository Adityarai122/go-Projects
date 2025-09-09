package routes

import (
	"net/http"
	"pratice/internals/handlers"
	"pratice/internals/middleware"

	"github.com/gorilla/mux"
)

func RegisterStudentRoutes(router *mux.Router) {
	// ✅ All routes wrapped with JWTMiddleware
	router.Handle("/api/students/get", middleware.JWTMiddleware(http.HandlerFunc(handlers.GetAllStudents))).Methods("GET")
	router.Handle("/api/students/create", middleware.JWTMiddleware(http.HandlerFunc(handlers.CreateStudent))).Methods("POST")
	router.Handle("/api/students/{id}/get", middleware.JWTMiddleware(http.HandlerFunc(handlers.GetById))).Methods("GET")
	router.Handle("/api/students/{id}/update", middleware.JWTMiddleware(http.HandlerFunc(handlers.UpdateStudent))).Methods("PUT")
	router.Handle("/api/students/{id}/delete", middleware.JWTMiddleware(http.HandlerFunc(handlers.DeleteStudent))).Methods("DELETE")
}
