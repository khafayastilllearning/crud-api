package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"github.com/rs/cors"

	"crud-api/database"
	"crud-api/models"
	"crud-api/routes"
)

func main() {

	database.Connect()

	database.DB.AutoMigrate(
		&models.Product{},
		&models.Order{},
		&models.OrderItem{},
	)

	router := mux.NewRouter()
	routes.RegisterRoutes(router)

	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET","POST","PUT","DELETE","OPTIONS"},
		AllowedHeaders: []string{"Content-Type"},
	})

	handler := c.Handler(router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Println("Server running on port", port)

	log.Fatal(http.ListenAndServe(":" + port, handler))
}