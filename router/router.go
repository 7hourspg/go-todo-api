package router

import (
	"go-todo/database"
	"go-todo/handlers"
	"go-todo/middleware"
	"go-todo/repositories"
	"go-todo/services"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetUpRouter(db database.Database) *gin.Engine {

	redis := database.NewRedisClient()

	todoRepo := repositories.NewTodoRepository(db.GetDB(), redis)
	todoServ := services.NewTodoServices(todoRepo)
	todoHandle := handlers.NewTodoHandler(todoServ)

	userRepo := repositories.NewUserRepository(db.GetDB(), redis)
	userServ := services.NewUserServices(userRepo)
	userHandle := handlers.NewUserHandlers(userServ)

	// ROUTER
	router := gin.Default()

	// CORS
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5500", "http://127.0.0.1:3000", "http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	router.Use(middleware.Logger())

	//PINGf
	router.GET("/ping", Health)

	// AUTH
	authRoute := router.Group("/auth")
	authRoute.Use(middleware.UserServContext(userServ))
	authRoute.POST("/login", handlers.Login)
	authRoute.POST("/register", handlers.Register)
	authRoute.GET("/refresh", handlers.RefreshToken)

	// ADMIN ROUTE
	adminRoute := router.Group("/admin")
	adminRoute.Use(middleware.RequireAuth(), middleware.RequireAdmin())

	adminRoute.GET("/todos", todoHandle.GetAllAdmin)
	adminRoute.GET("/users", userHandle.GetAllAdmin)

	base := router.Group("/")
	base.Use(middleware.RequireAuth())

	// TODO ROUTE
	todoRoute := base.Group("todo")
	todoRoute.POST("/", todoHandle.Create)
	todoRoute.DELETE("/:id", todoHandle.Delete)
	todoRoute.PUT("/:id", todoHandle.Update)
	todoRoute.GET("/:id", todoHandle.GetTodoByID)
	todoRoute.GET("/", todoHandle.GetAll)

	// USER ROUTE
	userRoute := base.Group("user")
	userRoute.GET("/", userHandle.GetByID)
	userRoute.DELETE("/", userHandle.Delete)
	userRoute.PUT("/", userHandle.Update)

	return router

}

func Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"Message": "Pong",
	})
}
