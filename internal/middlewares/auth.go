package middlewares

import "github.com/labstack/echo/v5"

func ServerHeader(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		c.Response().Header().Set("Server", "Go Echo Framework")
		return next(c)
	}
}
