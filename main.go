package main

import (
	"event-book-api/config"
	"event-book-api/router"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {
	database := config.Connect()

	router.RegisterRoutes(database)

	log.Println("Server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))

}
func init() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
}
