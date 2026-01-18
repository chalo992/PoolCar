package router

import (
	"github.com/chalo992/trip-service/cmd/config"
	"github.com/chalo992/trip-service/cmd/handlers"
	"github.com/chalo992/trip-service/cmd/middleware"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
)

func RouterTrip(r *echo.Echo, h *handlers.TripService) {
	api := r.Group("/api")
	trip := api.Group("/trip")
	trip.Use(echojwt.JWT([]byte(config.SecretKey)))
	trip.POST("/create", h.CreateTripHandler, middleware.DriverAutorizhation)
	trip.POST("/registerPassenger/:trip_id", h.RegisterPassenger, middleware.PassengerAutorizhation)
	trip.PATCH("/process/:trip_id", h.ProcessTrip, middleware.DriverAutorizhation)
}
