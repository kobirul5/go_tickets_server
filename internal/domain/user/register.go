package user

import (
	"gotickets/internal/auth"
	"gotickets/internal/config"
	"gotickets/internal/middlewares"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func RegisterUserRoutes(e *echo.Echo, db *gorm.DB, cfg *config.Config) {

	userRepository := NewRepository(db)
	jwtService := auth.NewJWTService(cfg.JWTSecret)
	userService := NewService(userRepository, jwtService)
	userHandler := NewHandler(userService)

	auth := e.Group("/api/v1/auth")

	auth.POST("/register", userHandler.CreateUser)
	auth.POST("/login", userHandler.Login)

	// Canonical user-detail route.
	api := e.Group("/api/v1")
	api.GET("/me", userHandler.GetMe, middlewares.AuthMiddleware(jwtService))
	api.GET("/user/:id", userHandler.GetUser)
	api.PATCH("/user/:id", userHandler.UpdateUser)

	// Backward-compatible alias for the previously registered auth route.
	auth.GET("/user/:id", userHandler.GetUser)

}
