package main

import (
	"log"
	"net/http"

	"backend/database"
	"backend/handlers"
)

func main() {
	database.Connect()
	database.Migrate()

	http.HandleFunc("/api/requests/vacation", handlers.HandleVacationRequests)
	http.HandleFunc("/api/requests/fund", handlers.HandleFundRequests)
	http.HandleFunc("/api/requests/general", handlers.HandleGeneralRequests)

	log.Println("Server running at http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
