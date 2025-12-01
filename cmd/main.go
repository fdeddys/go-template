package main

import (
	"log"
	"os"

	"did-app/config"
	"did-app/internal/database"
	"did-app/internal/model"
	"did-app/internal/router"

	"github.com/gin-gonic/gin"
)

func main() {

	log.Println("================================ CONFIG =================================")

	cfg, err := config.LoadConfig("./config")
	if err != nil {
		log.Fatalf("❌ Failed to load config: %v", err)
	}

	gin.SetMode(cfg.Server.Mode)
	// DEBUG: Print env variables
	log.Printf("Gin Mode: %s", gin.Mode())
	log.Printf("Environment: %s", os.Getenv("APP_ENV"))
	log.Printf("DB_HOST: %s", cfg.Database.Host)
	log.Printf("DB_PORT: %d", cfg.Database.Port)
	log.Printf("DB_USER: %s", cfg.Database.User)
	log.Printf("DB_NAME: %s", cfg.Database.DBName)

	// Connect to database
	db, err := database.PostgresDB(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}
	log.Println("Database connected successfully")

	// Auto migrate
	if err := db.AutoMigrate(&model.User{}); err != nil {
		log.Fatalf("Failed to migrate user : %v", err)
	}
	if err := db.AutoMigrate(&model.Product{}); err != nil {
		log.Fatalf("Failed to migrate product: %v", err)
	}

	// Setup Gin router
	appRouter := router.NewRouter(db)
	r := appRouter.Setup()

	// Start server
	port := cfg.Server.Port
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Printf("Health check: http://localhost:%s/health", port)
	log.Println(" ")
	log.Println("============================= END CONFIG =================================")
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

}
