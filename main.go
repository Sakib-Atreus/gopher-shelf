package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/sakib-atreus/gopher-shelf/config"
	"github.com/sakib-atreus/gopher-shelf/models"
	"github.com/sakib-atreus/gopher-shelf/routes"
	"github.com/sakib-atreus/gopher-shelf/seed"
)

func main() {
	// Load .env
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Connect DB
	config.ConnectDB()

	// Auto migrate
	config.DB.AutoMigrate(&models.User{}, &models.Book{})

	// Seed Admin User
	seed.SeedAdmin(config.DB)

	// Init Gin
	r := gin.Default()

	// Root route
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Welcome to Gopher Shelf API! Visit /books or /register",
		})
	})

	// Register routes
	routes.PublicRoutes(r)
	routes.ProtectedRoutes(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on port %s", port)
	r.Run(":" + port)
}
