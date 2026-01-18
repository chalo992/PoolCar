package application

import (
	"fmt"
	"net"
	"net/http"

	"github.com/chalo992/vehicle-service/cmd/handlers"
	"github.com/chalo992/vehicle-service/cmd/router"
	"github.com/chalo992/vehicle-service/internal/domain"
	"github.com/chalo992/vehicle-service/internal/repositories/postgreSql"
	"github.com/chalo992/vehicle-service/internal/service"
	vehiclepb "github.com/chalo992/vehicle-service/proto"
	"github.com/labstack/echo/v4"
	"google.golang.org/grpc"
)

type Server struct {
	App               *echo.Echo
	Address_ServerApi string
	Address_gRPC      string
}

func ErrorHandler(err error, c echo.Context) {
	if be, ok := err.(*domain.VehicleError); ok {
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

func NewApp(address_Api, address_gRPC string) *Server {
	e := echo.New()
	e.HTTPErrorHandler = ErrorHandler
	return &Server{
		App:               e,
		Address_ServerApi: address_Api,
		Address_gRPC:      address_gRPC,
	}
}

func (s *Server) StartServer() error {
	srv := http.Server{
		Addr:    s.Address_ServerApi,
		Handler: s.App,
	}

	pool, err := postgreSql.ConnectDB()
	if err != nil {
		return err
	}

	poolVehicle := postgreSql.NewPoolDbRepository(pool)
	serviceVehicle := service.NewRepositoryVehicle(poolVehicle)
	handlerVehicle := handlers.NewServiceVehicle(serviceVehicle)

	lis, err := net.Listen("tcp", s.Address_gRPC)
	if err != nil {
		return err
	}
	grpcServer := grpc.NewServer()
	vehiclepb.RegisterVehicleServiceServer(grpcServer, serviceVehicle)

	errChan := make(chan error, 2)

	go func() {
		fmt.Println("Servidor gRPC corriendo en:", s.Address_gRPC)
		if err := grpcServer.Serve(lis); err != nil {
			errChan <- err
		}
	}()

	router.InitRoutes(s.App, handlerVehicle)

	go func() {
		fmt.Println("Servidor HTTP corriendo en:", s.Address_ServerApi)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	return <-errChan
}
