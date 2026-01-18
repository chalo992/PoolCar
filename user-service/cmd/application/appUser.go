package application

import (
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/chalo992/user-service/cmd/handlers"
	"github.com/chalo992/user-service/cmd/rabbitmq"
	"github.com/chalo992/user-service/cmd/router"
	"github.com/chalo992/user-service/internal/domain"
	"github.com/chalo992/user-service/internal/repositories/postgreSql"
	"github.com/chalo992/user-service/internal/service"
	userpb "github.com/chalo992/user-service/proto"
	"github.com/labstack/echo/v4"
	"google.golang.org/grpc"
)

type Server struct {
	App                *echo.Echo
	Port_ServerHTTP    string
	Port_gRPC          string
	ConnVehicleService string
	RabbitAddress      string
	RabbitName         string
}

func ErrorHandler(err error, c echo.Context) {
	if be, ok := err.(*domain.UserError); ok {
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

func NewServer(port_serverHTTP, port_gRPC, connVehicleService, rabbitAddress, rabbitName string) (*Server, *rabbitmq.Rabbit, error) {
	e := echo.New()
	e.HTTPErrorHandler = ErrorHandler
	r, err := rabbitmq.NewRabbit(rabbitAddress, rabbitName)
	if err != nil {
		return nil, nil, err
	}
	return &Server{
		App:                e,
		Port_ServerHTTP:    port_serverHTTP,
		Port_gRPC:          port_gRPC,
		ConnVehicleService: connVehicleService,
		RabbitAddress:      rabbitAddress,
		RabbitName:         rabbitName,
	}, r, nil
}

func (s *Server) StartServer(r *rabbitmq.Rabbit) error {
	srv := &http.Server{
		Addr:    s.Port_ServerHTTP,
		Handler: s.App,
	}

	pool, err := postgreSql.ConnectDB()
	if err != nil {
		log.Fatal(err)
	}

	poolDb := postgreSql.NewPoolDB(pool)
	serviceUser := service.NewRespositoryService(poolDb, s.ConnVehicleService)
	handlerUser := handlers.NewServicesUser(serviceUser)
	rabbit, err := rabbitmq.NewRabbitmqConn(r, handlerUser.ServiceUser)
	if err != nil {
		return err
	}
	go rabbit.ConsumeMsgRabbit()
	router.RoutesUser(handlerUser, s.App)

	lis, err := net.Listen("tcp", s.Port_gRPC)
	if err != nil {
		return err
	}
	grpcServer := grpc.NewServer()
	userpb.RegisterUserServiceServer(grpcServer, serviceUser)
	errChan := make(chan error, 2)

	go func() {
		fmt.Println("Servidor gRPC corriendo en:", s.Port_gRPC)
		if err := grpcServer.Serve(lis); err != nil {
			errChan <- err
		}
	}()

	go func() {
		fmt.Println("Servidor HTTP corriendo en:", s.Port_ServerHTTP)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			errChan <- err
		}
	}()

	return <-errChan
}
