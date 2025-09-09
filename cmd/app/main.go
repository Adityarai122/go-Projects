package main

import (
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"

	"pratice/internals/configdb"
	"pratice/internals/routes"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	if !configdb.ConnectMongo() {
		log.Fatal("Failed to connect to MongoDB")
		os.Exit(1)
	}
	router := mux.NewRouter()
	routes.RegisterStudentRoutes(router)
	routes.RegisterTeacherRoutes(router)
	routes.RegisterAuthRoutes(router)
	server:=&http.Server{
		Addr: ":8080",
		Handler: router,
	}
	slog.Info("Server started on port 8080")
	fmt.Print("server running.....")

	err=server.ListenAndServe()
	if err!=nil{
			log.Fatal(err)
			return
	}
}
