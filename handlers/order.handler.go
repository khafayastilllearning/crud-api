package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"

	"crud-api/database"
	"crud-api/models"
	"crud-api/services"
	"crud-api/utils"
)

type CreateOrderRequest struct {
	CustomerName string `json:"customer_name"`
	Payment      string `json:"payment_method"`
	Items []struct {
		ProductID uint `json:"product_id"`
		Quantity  int  `json:"quantity"`
	} `json:"items"`
}

func GetOrders(w http.ResponseWriter,r *http.Request){

	var orders []models.Order

	database.DB.
	Preload("Items").
	Preload("Items.Product").
	Find(&orders)

	utils.JSON(w,orders)
}

func GetOrder(w http.ResponseWriter,r *http.Request){

	id := mux.Vars(r)["id"]

	var order models.Order

	idInt,_ := strconv.Atoi(id)

	if err := database.DB.
	Preload("Items").
	Preload("Items.Product").
	First(&order,idInt).Error; err != nil {

		utils.Error(w,"Order not found",404)
		return
	}

	utils.JSON(w,order)
}

func CreateOrder(w http.ResponseWriter,r *http.Request){

	var req CreateOrderRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil{
		utils.Error(w,"Invalid request",400)
		return
	}

	var items []services.ItemRequest

	for _,i := range req.Items{
		items = append(items, services.ItemRequest{
			ProductID: i.ProductID,
			Quantity: i.Quantity,
		})
	}

	order,err := services.CreateOrder(req.CustomerName,req.Payment,items)

	if err != nil{
		utils.Error(w,err.Error(),400)
		return
	}

	utils.JSON(w,order)
}

func ShipOrder(w http.ResponseWriter,r *http.Request){

	id := mux.Vars(r)["id"]

	var order models.Order

	if err := database.DB.First(&order,id).Error; err != nil{
		utils.Error(w,"Order not found",404)
		return
	}

	now := time.Now()

	order.Status = models.StatusShipped
	order.ShippedAt = &now

	database.DB.Save(&order)

	utils.JSON(w,order)
}

func CompleteOrder(w http.ResponseWriter,r *http.Request){

	id := mux.Vars(r)["id"]

	var order models.Order

	if err := database.DB.First(&order,id).Error; err != nil{
		utils.Error(w,"Order not found",404)
		return
	}

	now := time.Now()

	order.Status = models.StatusCompleted
	order.CompletedAt = &now

	database.DB.Save(&order)

	utils.JSON(w,order)
}

func DeleteOrder(w http.ResponseWriter,r *http.Request){

	id := mux.Vars(r)["id"]

	var order models.Order

	database.DB.Delete(&order,id)

	utils.JSON(w,map[string]string{
		"message":"Deleted",
	})
}

func RejectOrder(w http.ResponseWriter, r *http.Request) {

	id := mux.Vars(r)["id"]

	var order models.Order

	if err := database.DB.First(&order, id).Error; err != nil {
		utils.Error(w, "Order not found", 404)
		return
	}

	var body struct {
		Reason string `json:"reason"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		utils.Error(w, "Invalid request body", 400)
		return
	}

	now := time.Now()
	reason := body.Reason

	order.Status = models.StatusRejected
	order.RejectAt = &now
	order.RejectReason = &reason

	database.DB.Save(&order)

	utils.JSON(w, order)
}