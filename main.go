package main

import (
	"e-commerce-api/controllers"
	"e-commerce-api/models"
	"e-commerce-api/utils"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"
	"github.com/google/uuid"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Load .env file
	godotenv.Load()

	// Get database URL from environment variable or use default
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "host=localhost user=postgres password=postgres dbname=ecommerce port=5432 sslmode=disable"
	}

	// Initialize Database
	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}

	// Migrate the schema
	err = db.AutoMigrate(&models.Product{}, &models.Order{}, &models.OrderItem{}, &models.User{})
	if err != nil {
		log.Fatal("failed to migrate database:", err)
	}

	// Seed initial data if database is empty
	seedData(db)

	r := gin.Default()

	// Setup CORS - Allow frontend (assuming localhost:5173 for Vite)
	r.Use(cors.Default())

	// API Routes
	api := r.Group("/api")
	{
		// Auth Routes
		auth := api.Group("/auth")
		{
			auth.POST("/register", controllers.Register(db))
			auth.POST("/login", controllers.Login(db))
		}

		// Public Routes
		api.GET("/products", getProducts(db))
		api.GET("/products/:id", getProductByID(db))
		api.POST("/orders", createOrder(db))

		// Admin Routes
		admin := api.Group("/admin")
		admin.Use(utils.AuthMiddleware(), utils.AdminMiddleware())
		{
			admin.POST("/products", controllers.CreateProduct(db))
			admin.PUT("/products/:id", controllers.UpdateProduct(db))
			admin.DELETE("/products/:id", controllers.DeleteProduct(db))
		}
	}

	fmt.Println("Server is running on :8080")
	r.Run(":8080")
}

func seedData(db *gorm.DB) {
	var count int64
	db.Model(&models.Product{}).Count(&count)
		if count == 0 {
			products := []models.Product{
				{ID: uuid.New().String(), Name: "Laptop", Description: "High-performance laptop", Price: 999.99, ImageURL: "https://picsum.photos/400/300?random=1"},
				{ID: uuid.New().String(), Name: "Smartphone", Description: "Latest smartphone", Price: 699.99, ImageURL: "https://picsum.photos/400/300?random=2"},
				{ID: uuid.New().String(), Name: "Headphones", Description: "Noise-cancelling headphones", Price: 199.99, ImageURL: "https://picsum.photos/400/300?random=3"},
			}
			for _, p := range products {
			db.Create(&p)
		}
	}
}

func getProducts(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var products []models.Product
		if err := db.Find(&products).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch products"})
			return
		}
		c.JSON(http.StatusOK, products)
	}
}

func getProductByID(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		var product models.Product
		if err := db.First(&product, "id = ?", id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
			return
		}
		c.JSON(http.StatusOK, product)
	}
}

func createOrder(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var order models.Order
		if err := c.ShouldBindJSON(&order); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Generate order ID if not provided
		if order.ID == "" {
			order.ID = uuid.New().String()
		}

		// Create order
		if err := db.Create(&order).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order"})
			return
		}

		// Create order items
		for i := range order.Items {
			order.Items[i].ID = 0 // Reset ID for new record
			order.Items[i].OrderID = order.ID
			if err := db.Create(&order.Items[i]).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order items"})
				return
			}
		}

		c.JSON(http.StatusCreated, order)
	}
}