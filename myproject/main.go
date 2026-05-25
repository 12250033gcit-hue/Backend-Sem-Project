package main

import (
	"log"
	"net/http"
	"os"
	"ride_backend/db"
	"ride_backend/routes"
)

func main() {
	db.Connect()

	r := routes.SetupRoutes()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("✓ Server listening on http://localhost:" + port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
