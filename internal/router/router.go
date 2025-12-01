package router

import (
	"did-app/internal/controller"
	"did-app/internal/middleware"
	"did-app/internal/repository"
	"did-app/internal/service"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Router struct {
	db *gorm.DB
}

func NewRouter(db *gorm.DB) *Router {
	return &Router{
		db: db,
	}
}

func (r *Router) Setup() *gin.Engine {

	if gin.Mode() != gin.ReleaseMode {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}
	log.Printf("Gin running in %s mode", gin.Mode())

	router := gin.Default()

	// Middleware
	router.Use(middleware.CORS())

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Server is running",
		})
	})

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		r.setupUserRoutes(v1)
		r.setupProductRoutes(v1)
		// r.setupAuthRoutes(v1)
	}
	return router
}

func (r *Router) setupUserRoutes(rg *gin.RouterGroup) {

	userRepo := repository.NewUserRepository(r.db)
	userService := service.NewUserService(userRepo)
	userController := controller.NewUserController(userService)

	users := rg.Group("/users")
	{
		users.POST("", userController.CreateUser)
		users.GET("", userController.GetAllUsers)
		users.GET("/:id", userController.GetUser)
		users.PUT("/:id", userController.UpdateUser)
		users.DELETE("/:id", userController.DeleteUser)
	}
}

func (r *Router) setupProductRoutes(rg *gin.RouterGroup) {
	productRepo := repository.NewProductRepository(r.db)
	productService := service.NewProductService(productRepo)
	productController := controller.NewProductController(productService)

	products := rg.Group("/products")
	{
		products.POST("", productController.CreateProduct)
		products.GET("", productController.GetAllProducts)
		products.GET("/:id", productController.GetProduct)
		products.PUT("/:id", productController.UpdateProduct)
		products.DELETE("/:id", productController.DeleteProduct)
	}
}
