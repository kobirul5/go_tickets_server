package booking

import (
	"gotickets/internal/auth"
	"gotickets/internal/config"
	"gotickets/internal/event"
	"gotickets/internal/middlewares"

	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

func RegisterBookingRoutes(e *echo.Echo, db *gorm.DB, cfg *config.Config) {
	bookingRepository := NewRepository(db)
	eventRepository := event.NewRepository(db)
	bookingService := NewService(bookingRepository, eventRepository)
	bookingHandler := NewHandler(bookingService)
	jwtService := auth.NewJWTService(cfg.JWTSecret)

	api := e.Group("/api/v1", middlewares.AuthMiddleware(jwtService))
	api.POST("/bookings", bookingHandler.Create)
	api.GET("/bookings", bookingHandler.GetMyBookings)
	api.GET("/bookings/all", bookingHandler.GetAll)
	api.GET("/bookings/:id", bookingHandler.GetMyBookingByID)
	api.DELETE("/bookings/:id", bookingHandler.Delete)
}
