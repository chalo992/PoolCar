package application

import (
	"fmt"
	"net/http"

	"github.com/chalo992/trip-service/cmd/handlers"
	"github.com/chalo992/trip-service/cmd/rabbitmq"
	"github.com/chalo992/trip-service/cmd/router"
	"github.com/chalo992/trip-service/internal/domain"
	"github.com/chalo992/trip-service/internal/repositories/postgreSql"
	"github.com/chalo992/trip-service/internal/service"
	"github.com/labstack/echo/v4"
)

type Server struct {
	Address         string
	App             *echo.Echo
	User_gRPC       string
	Vehicle_gRPC    string
	RabbitAddress   string
	RabbitQueueName string
}

func ErrorHandler(err error, c echo.Context) {
	if be, ok := err.(*domain.TripError); ok {
		c.JSON(be.HttpStatus, map[string]string{
			"error": be.Message,
		})
		return
	}

	if he, ok := err.(*echo.HTTPError); ok {
		c.JSON(he.Code, he.Message)
		return
	}

	c.JSON(500, map[string]string{"error": err.Error()})
}

func NewServer(addressApi, grpcUser, grpcVehicle string) *Server {
	e := echo.New()
	e.HTTPErrorHandler = ErrorHandler
	return &Server{
		Address:      addressApi,
		App:          e,
		User_gRPC:    grpcUser,
		Vehicle_gRPC: grpcVehicle,
	}
}

func (s *Server) StartServer(r *rabbitmq.Rabbit) error {
	srv := &http.Server{
		Addr:    s.Address,
		Handler: s.App,
	}

	poolDB, err := postgreSql.ConnectDB()
	if err != nil {
		return err
	}

	pool := postgreSql.NewRepostoryTrip(poolDB)
	serviceTrip, err := service.NewTripRepository(pool, s.User_gRPC, s.Vehicle_gRPC, r)
	if err != nil {
		return err
	}
	handlerTrip := handlers.NewTripService(serviceTrip)
	router.RouterTrip(s.App, handlerTrip)
	fmt.Println("Servidor corriendo en: ", s.Address)
	return srv.ListenAndServe()
}
