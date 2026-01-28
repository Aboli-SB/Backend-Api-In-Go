package main

import (
	"log"
	"net/http"
	"os"

	"CRUD/db"
	"CRUD/handlers"

	"github.com/joho/godotenv"
)

func main() {
	log.Println("Starting CRUD service...")

	// Load env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// DB connection
	err = db.Connect()
	if err != nil {
		log.Fatal("DB connection failed:", err)
	}

	// Routes
	http.HandleFunc("/user", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.GetUser(w, r)
		case http.MethodPost:
			handlers.CreateUser(w, r)
		case http.MethodPut:
			handlers.UpdateUser(w, r)
		case http.MethodDelete:
			handlers.DeleteUser(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	port := os.Getenv("PORT")
	log.Println("Server running on port", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
