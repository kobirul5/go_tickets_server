package middlewares

import (
	"gotickets/internal/auth"
	"gotickets/internal/httpresponse"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"
)

func AuthMiddleware(jwtService auth.JWTService) echo.MiddlewareFunc {

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {

			// extract token from the authorization header
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return httpresponse.Error(c, http.StatusUnauthorized, "Missing authorization header", nil)
			}
			// check bearer scheme
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				return httpresponse.Error(c, http.StatusUnauthorized, "Invalid authorization header format", nil)
			}
			tokenString := parts[1]
			//validate token

			claims, err := jwtService.ValidateToken(tokenString)
			if err != nil {
				return httpresponse.Error(c, http.StatusUnauthorized, "Invalid token", nil)
			}

			// store user info in context for handlers
			c.Set("user_id", claims.UserId)
			c.Set("name", claims.Name)
			c.Set("email", claims.Email)

			return next(c)
		}
	}

}
