package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/chalo992/trip-service/internal/domain"
	"github.com/chalo992/trip-service/internal/ports"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

type TripService struct {
	Service ports.ServiceTrip
}

func NewTripService(s ports.ServiceTrip) *TripService {
	return &TripService{Service: s}
}

func (s *TripService) CreateTripHandler(c echo.Context) error {
	var trip domain.Trip
	if err := c.Bind(&trip); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, echo.Map{
			"message": "JSON inválido",
		})
	}

	id := getIdUser(c)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	t, err := s.Service.CreateTrip(ctx, trip, id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, echo.Map{
		"message": "Viaje creado exitosamente",
		"data":    t,
	})

}

func (s *TripService) RegisterPassenger(c echo.Context) error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	tripString_id := c.Param("trip_id")
	trip_id, err := strconv.Atoi(tripString_id)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, echo.Map{
			"message": "Trip inválido",
		})
	}
	user_id := getIdUser(c)
	passanger, err := s.Service.RegisterPassenger(ctx, user_id, int64(trip_id))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message": "Pasajero agregado correctamente",
		"data":    passanger,
	})

}

func (s *TripService) ProcessTrip(c echo.Context) error {

	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()

	trip_id := c.Param("trip_id")
	tripInt, err := strconv.Atoi(trip_id)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, echo.Map{
			"message": "Viaje inválido",
		})
	}

	driver_id := getIdUser(c)

	err = s.Service.ProcessTrip(ctx, int64(tripInt), driver_id)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message": "Viaje procesado con éxito",
	})
}

func getIdUser(c echo.Context) int64 {
	user := c.Get("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	id := claims["id"].(float64)
	return int64(id)
}
