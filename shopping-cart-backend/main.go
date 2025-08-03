package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"shopping-cart/controllers"
	"shopping-cart/initializers"
	"shopping-cart/middleware"
	"shopping-cart/models"
)

func init() {
	// Load environment variables from .env
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	// Connect to database
	initializers.ConnectDB()
	models.DB = initializers.DB
}

func main() {
	// Initialize Gin router
	router := gin.Default()

	// Configure CORS
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Auto migrate database models
	initializers.DB.AutoMigrate(
		&models.User{},
		&models.Product{},
		&models.Cart{},
		&models.CartItem{},
		&models.Order{},
		&models.OrderItem{},
	)

	// Public Routes
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "Shopping Cart Backend is running ✅"})
	})
	router.POST("/register", controllers.Register)
	router.POST("/login", controllers.Login)
	router.GET("/products", controllers.GetProducts)
	router.POST("/products", controllers.CreateProduct)
	router.GET("/products/:id", controllers.GetProductByID)
	router.PUT("/products/:id", controllers.UpdateProduct)
	router.DELETE("/products/:id", controllers.DeleteProduct)
	router.GET("/users", controllers.GetUsers)

	// Protected Routes (JWT Auth Required)
	auth := router.Group("/")
	auth.Use(middleware.RequireAuth)
	{
		auth.POST("/cart/add", controllers.AddToCart)
		auth.GET("/cart/:id", controllers.GetCart)
		auth.DELETE("/cart/remove/:id", controllers.RemoveFromCart)
		auth.POST("/checkout/:id", controllers.Checkout)
		auth.POST("/logout", controllers.Logout)
	}

	// Start the server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Default fallback
	}
	log.Printf("Server running on port %s", port)
	router.Run(":" + port)
}