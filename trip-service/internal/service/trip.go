package service

import (
	"context"
	"encoding/json"
	"time"

	"github.com/chalo992/trip-service/cmd/rabbitmq"
	"github.com/chalo992/trip-service/internal/domain"
	"github.com/chalo992/trip-service/internal/ports"
	userpb "github.com/chalo992/user-service/proto"
	vehiclepb "github.com/chalo992/vehicle-service/proto"
	"github.com/rabbitmq/amqp091-go"
	"google.golang.org/grpc"
)

type TripRepository struct {
	Repository     ports.RepositoryTrip
	UserService    userpb.UserServiceClient
	VehicleService vehiclepb.VehicleServiceClient
	Rabbit         *rabbitmq.Rabbit
}

func NewTripRepository(r ports.RepositoryTrip, connUserService, connVehicleService string, rabbit *rabbitmq.Rabbit) (*TripRepository, error) {
	connUser, err := grpc.Dial(connUserService, grpc.WithInsecure())
	if err != nil {
		return nil, err
	}

	connVehicle, err := grpc.Dial(connVehicleService, grpc.WithInsecure())
	if err != nil {
		return nil, err
	}

	clientUser := userpb.NewUserServiceClient(connUser)
	clientVehicle := vehiclepb.NewVehicleServiceClient(connVehicle)

	return &TripRepository{
		Repository:     r,
		UserService:    clientUser,
		VehicleService: clientVehicle,
		Rabbit:         rabbit,
	}, nil
}

func (r *TripRepository) CreateTrip(ctx context.Context, trip domain.Trip, id int64) (domain.Trip, error) {

	ok, err := r.UserService.GetUserBalance(ctx, &userpb.IdUserRequest{Id: id})
	err = AnalyzeError(err)
	if err != nil {
		return domain.Trip{}, err
	}

	driver_id, err := r.VehicleService.GetIdDriver(ctx, &vehiclepb.IdVehicleRequest{Id: trip.VehicleId})
	err = AnalyzeError(err)
	if err != nil {
		return domain.Trip{}, err
	}

	if driver_id.GetId() != id {
		return domain.Trip{}, domain.ErrorVehicleDriver()
	}

	if !ok.GetBalance() {
		return domain.Trip{}, domain.ErrorNegativeBalance()
	}
	trip.State = "Create"

	date, err := time.Parse("02/01/2006 15:04:05", trip.TripDate)
	if err != nil {
		return domain.Trip{}, domain.ErrorParseDate()
	}
	t, err := r.Repository.CreateTripDB(ctx, trip, id, date)
	if err != nil {
		return domain.Trip{}, err
	}

	return t, nil
}

func (r *TripRepository) RegisterPassenger(ctx context.Context, id_user, id_trip int64) (domain.Passenger, error) {

	passanger := domain.Passenger{}

	trip, date, err := r.Repository.GetTripDB(ctx, id_trip)
	if err != nil {
		return passanger, err
	}

	if time.Now().After(*date) || int(date.Sub(time.Now()).Hours()/24) <= 2 {
		return passanger, domain.ErrorRegisterTripOutOfRange()
	}

	balanceOK, err := r.UserService.GetUserBalance(ctx, &userpb.IdUserRequest{Id: id_user})
	err = AnalyzeError(err)
	if err != nil {
		return passanger, err
	}

	if !balanceOK.GetBalance() {
		return passanger, domain.ErrorNegativeBalance()
	}

	capacity, err := r.VehicleService.GetVehicleCapacity(ctx, &vehiclepb.IdVehicleRequest{Id: trip.VehicleId})
	err = AnalyzeError(err)
	if err != nil {
		return passanger, err
	}

	if len(trip.Passengers) == int(capacity.GetCapacity()) {
		return passanger, domain.ErrorNotPlaces()
	}

	passanger.PassengerId = id_user
	passanger.TripId = id_trip

	passanger, err = r.Repository.RegisterPassengerDB(ctx, passanger)
	if err != nil {
		return domain.Passenger{}, err
	}

	return passanger, nil
}

func (r *TripRepository) ProcessTrip(ctx context.Context, trip_id, driver_id int64) error {

	trip, _, err := r.Repository.GetTripDB(ctx, trip_id)
	if err != nil {
		return err
	}

	if trip.State == "Process" {
		return domain.ErrorTripProcess()
	}

	amount := trip.TotalCost / float32(len(trip.Passengers))

	passangerTrip := domain.PayTrip{
		UserId: driver_id,
		Amount: amount,
		Type:   "DriverTrip",
	}

	err = r.PublishEvent(passangerTrip)
	if err != nil {
		return err
	}

	for _, p := range trip.Passengers {
		if p.PassengerId == driver_id {
			continue
		}
		event := domain.PayTrip{
			UserId: p.PassengerId,
			Amount: amount,
			Type:   "PassengerTrip",
		}
		err = retry(ctx, 4, time.Second, func() error {
			return r.PublishEvent(event)
		})

		if err != nil {
			return err
		}
	}

	trip.State = "Process"
	err = retry(ctx, 3, 30*time.Millisecond, func() error {
		return r.Repository.UpdateStateTripDB(ctx, trip)
	})
	if err != nil {
		return err
	}
	return nil
}

func retry(ctx context.Context, attempts int, delay time.Duration, fn func() error) error {
	var err error

	for i := 0; i < attempts; i++ {
		// chequea cancelación del contexto
		if ctx.Err() != nil {
			return ctx.Err()
		}

		err = fn()
		if err == nil {
			return nil
		}

		// si no es el último intento, esperamos
		if i < attempts-1 {
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}

	return err
}

func (r *TripRepository) PublishEvent(passangerTrip domain.PayTrip) error {
	body, err := json.Marshal(passangerTrip)
	if err != nil {
		return err
	}

	return r.Rabbit.RabbitChannel.Publish(
		"",
		r.Rabbit.RabbitNameQueue,
		false,
		false,
		amqp091.Publishing{
			ContentType: "aplication/json",
			Body:        body,
		},
	)
}

func AnalyzeError(err error) error {
	if err != nil {
		errService := domain.Error_gRPC_Service(err)
		if errService != nil {
			return errService
		}
		return err
	}

	return nil
}
