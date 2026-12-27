package event

import (
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func RegisterEventRoutes(e *echo.Echo, db *gorm.DB) {
	repository := NewRepository(db)
	eventService := NewService(repository)
	eventHandler := NewHandler(eventService)

	api := e.Group("/api/v1")
	api.POST("/events", eventHandler.Create)
	api.GET("/events", eventHandler.GetAll)
	api.GET("/events/:id", eventHandler.GetByID)
	api.PATCH("/events/:id", eventHandler.Update)
	api.DELETE("/events/:id", eventHandler.Delete)
}
