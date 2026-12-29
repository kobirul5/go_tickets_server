package booking

import (
	"gotickets/internal/auth"
	"gotickets/internal/event"
	"gotickets/internal/middlewares"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func RegisterBookingRoutes(e *echo.Echo, db *gorm.DB) {
	bookingRepository := NewRepository(db)
	eventRepository := event.NewRepository(db)
	bookingService := NewService(bookingRepository, eventRepository)
	bookingHandler := NewHandler(bookingService)
	jwtService := auth.NewJWTService("")

	api := e.Group("/api/v1", middlewares.AuthMiddleware(jwtService))
	api.POST("/bookings", bookingHandler.Create)
}
