package routes

import (
	"github.com/gorilla/mux"

	"crud-api/handlers"
)

func RegisterRoutes(router *mux.Router){

	router.HandleFunc("/products",handlers.GetProducts).Methods("GET")
	router.HandleFunc("/products/{id}",handlers.GetProduct).Methods("GET")
	router.HandleFunc("/products",handlers.CreateProduct).Methods("POST")
	router.HandleFunc("/products/{id}",handlers.UpdateProduct).Methods("PUT")
	router.HandleFunc("/products/{id}",handlers.DeleteProduct).Methods("DELETE")

	router.HandleFunc("/orders",handlers.GetOrders).Methods("GET")
	router.HandleFunc("/orders",handlers.CreateOrder).Methods("POST")
	router.HandleFunc("/orders/{id}",handlers.GetOrder).Methods("GET")
	router.HandleFunc("/orders/{id}/ship",handlers.ShipOrder).Methods("PUT")
	router.HandleFunc("/orders/{id}/complete",handlers.CompleteOrder).Methods("PUT")
	router.HandleFunc("/orders/{id}/reject",handlers.RejectOrder).Methods("PUT")
	router.HandleFunc("/orders/{id}",handlers.DeleteOrder).Methods("DELETE")
}