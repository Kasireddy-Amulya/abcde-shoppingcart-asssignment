package main

import (
	"shoppingcart/models"
	"shoppingcart/routes"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	db, _ := gorm.Open(sqlite.Open("shop.db"), &gorm.Config{})
	db.AutoMigrate(&models.User{}, &models.Item{}, &models.Cart{}, &models.CartItem{}, &models.Order{})

	r := gin.Default()
	routes.RegisterRoutes(r, db)
	r.Run(":8080")
}