package main

import (
	"log"
	"net/http"

	"todo-app/src/db"
	"todo-app/src/handlers"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading the .env file")
	}
	db.Connect()
	r := mux.NewRouter()

	// Auth routes
	r.HandleFunc("/login", handlers.LoginHandler).Methods("GET")
	r.HandleFunc("/callback", handlers.CallbackHandler).Methods("GET")
	// r.HandleFunc("/logout", handlers.Logout).Methods("GET")

	port := ":8080"
	log.Printf("Server is running on http://localhost%s", port)
	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatalf("Could not start server: %s", err)
	}
}
