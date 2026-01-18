package middleware

import (
	"net/http"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

func DriverAutorizhation(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		user := c.Get("user").(*jwt.Token)
		claims := user.Claims.(jwt.MapClaims)
		role := claims["role"].(string)

		if role != "driver" {
			return echo.NewHTTPError(http.StatusUnauthorized, "No tenés permiso para realizar esta acción")
		}
		return next(c)
	}
}

func PassengerAutorizhation(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		user := c.Get("user").(*jwt.Token)
		claims := user.Claims.(jwt.MapClaims)
		role := claims["role"].(string)

		if role != "passenger" {
			return echo.NewHTTPError(http.StatusUnauthorized, "No tenés permiso para realizar esta acción")
		}
		return next(c)
	}
}
