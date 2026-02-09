package routes

import (
	"shoppingcart/middleware"
	"shoppingcart/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

func RegisterRoutes(r *gin.Engine, db *gorm.DB) {

	r.POST("/users", func(c *gin.Context) {
		var u models.User
		c.BindJSON(&u)
		db.Create(&u)
		c.JSON(200, u)
	})

	r.GET("/users", func(c *gin.Context) {
		var users []models.User
		db.Find(&users)
		c.JSON(200, users)
	})

	r.POST("/users/login", func(c *gin.Context) {
		var req models.User
		var user models.User
		c.BindJSON(&req)
		if db.Where("username=? AND password=?", req.Username, req.Password).First(&user).Error != nil {
			c.JSON(401, gin.H{"error": "Invalid credentials"})
			return
		}
		user.Token = uuid.New().String()
		db.Save(&user)
		c.JSON(200, gin.H{"token": user.Token})
	})

	r.POST("/items", func(c *gin.Context) {
		var i models.Item
		c.BindJSON(&i)
		db.Create(&i)
		c.JSON(200, i)
	})

	r.GET("/items", func(c *gin.Context) {
		var items []models.Item
		db.Find(&items)
		c.JSON(200, items)
	})

	r.POST("/carts", middleware.Auth(db), func(c *gin.Context) {
		user := c.MustGet("user").(models.User)
		var req struct{ ItemID uint }
		c.BindJSON(&req)

		var cart models.Cart
		db.FirstOrCreate(&cart, models.Cart{UserID: user.ID})
		db.Create(&models.CartItem{CartID: cart.ID, ItemID: req.ItemID})
		c.JSON(200, gin.H{"cart_id": cart.ID})
	})

	r.GET("/carts", func(c *gin.Context) {
		var carts []models.Cart
		db.Preload("Items").Find(&carts)
		c.JSON(200, carts)
	})

	r.POST("/orders", middleware.Auth(db), func(c *gin.Context) {
		user := c.MustGet("user").(models.User)
		var cart models.Cart
		db.Where("user_id=?", user.ID).First(&cart)
		order := models.Order{UserID: user.ID, CartID: cart.ID}
		db.Create(&order)
		c.JSON(200, order)
	})

	r.GET("/orders", func(c *gin.Context) {
		var orders []models.Order
		db.Find(&orders)
		c.JSON(200, orders)
	})
}