package router

import (
	"github.com/chalo992/vehicle-service/cmd/config"
	"github.com/chalo992/vehicle-service/cmd/handlers"
	"github.com/chalo992/vehicle-service/cmd/middleware"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
)

func InitRoutes(r *echo.Echo, h *handlers.ServiceVehicle) {
	api := r.Group("/api")
	vehicle := api.Group("/vehicle")
	vehicle.Use(echojwt.JWT([]byte(config.SecretKey)), middleware.DriverAutorizhation)
	vehicle.POST("/create", h.CreateVehicle)
}
