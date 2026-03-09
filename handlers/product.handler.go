package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"crud-api/database"
	"crud-api/models"
	"crud-api/utils"
)

func GetProducts(w http.ResponseWriter, r *http.Request) {

	var products []models.Product
	database.DB.Find(&products)

	utils.JSON(w, products)
}

func GetProduct(w http.ResponseWriter, r *http.Request) {

	id := mux.Vars(r)["id"]

	var product models.Product

	if err := database.DB.First(&product, id).Error; err != nil {
		utils.Error(w,"Product not found",404)
		return
	}

	utils.JSON(w, product)
}

func CreateProduct(w http.ResponseWriter, r *http.Request) {

	var product models.Product

	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		utils.Error(w,"Invalid request",400)
		return
	}

	product.Status = models.ProductAvailable

	database.DB.Create(&product)

	utils.JSON(w, product)
}

func UpdateProduct(w http.ResponseWriter, r *http.Request) {

	id := mux.Vars(r)["id"]

	idInt,_ := strconv.Atoi(id)

	var product models.Product

	if err := database.DB.First(&product,idInt).Error; err != nil {
		utils.Error(w,"Product not found",404)
		return
	}

	json.NewDecoder(r.Body).Decode(&product)

	database.DB.Save(&product)

	utils.JSON(w,product)
}

func DeleteProduct(w http.ResponseWriter, r *http.Request) {

	id := mux.Vars(r)["id"]

	idInt,_ := strconv.Atoi(id)

	var product models.Product

	database.DB.Delete(&product,idInt)

	utils.JSON(w,map[string]string{
		"message":"Deleted",
	})
}