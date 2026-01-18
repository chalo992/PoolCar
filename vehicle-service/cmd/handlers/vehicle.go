package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/chalo992/vehicle-service/internal/domain"
	"github.com/chalo992/vehicle-service/internal/ports"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

type ServiceVehicle struct {
	Service ports.VehicleService
}

func NewServiceVehicle(s ports.VehicleService) *ServiceVehicle {
	return &ServiceVehicle{Service: s}
}

func (s *ServiceVehicle) CreateVehicle(c echo.Context) error {
	vehicle := new(domain.Vehicle)
	if err := c.Bind(vehicle); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "JSON inválido")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	id := getIdUser(c)
	vehicle, err := s.Service.CreateVehicle(ctx, vehicle, id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, echo.Map{
		"message": "Vehiculo registrado correctamente",
		"data":    vehicle,
	})
}

func getIdUser(c echo.Context) int64 {
	user := c.Get("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	id := claims["id"].(float64)
	return int64(id)
}
