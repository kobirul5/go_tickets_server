package server

import (
	"fmt"
	"gotickets/internal/config"
	"gotickets/internal/domain/booking"
	"gotickets/internal/domain/event"
	"gotickets/internal/domain/user"
	"gotickets/internal/httpresponse"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"gorm.io/gorm"
)

type CustomValidator struct {
	validator *validator.Validate
}

func (cv *CustomValidator) Validate(i any) error {
	if err := cv.validator.Struct(i); err != nil {
		// Optionally return the error to let each route control the status code.
		return echo.ErrBadRequest.Wrap(err)
	}
	return nil
}

func StartServer(db *gorm.DB, cfg *config.Config) {

	db.AutoMigrate(&user.User{}, &event.Event{}, &booking.Booking{})
	e := echo.New()
	e.HTTPErrorHandler = httpresponse.EchoHTTPErrorHandler
	e.Validator = &CustomValidator{validator: validator.New()}
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	e.GET("/", func(c *echo.Context) error {
		return httpresponse.Success(c, http.StatusOK, "Welcome", map[string]string{"message": "Hello, World!"})
	})

	e.GET("/health", func(c *echo.Context) error {
		return httpresponse.Success(c, http.StatusOK, "Service is healthy", map[string]string{"status": "ok"})
	})

	user.RegisterUserRoutes(e, db, cfg)
	event.RegisterEventRoutes(e, db)
	booking.RegisterBookingRoutes(e, db, cfg)

	port := fmt.Sprintf(":%s", cfg.Port)

	if err := e.Start(port); err != nil {
		e.Logger.Error("failed to start server", "erro r", err)
	}
}
