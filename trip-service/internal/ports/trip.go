package ports

import (
	"context"
	"time"

	"github.com/chalo992/trip-service/internal/domain"
)

type ServiceTrip interface {
	CreateTrip(ctx context.Context, trip domain.Trip, id int64) (domain.Trip, error)
	RegisterPassenger(ctx context.Context, passanger_id, trip_id int64) (domain.Passenger, error)
	ProcessTrip(ctx context.Context, trip_id, driver_id int64) error
}

type RepositoryTrip interface {
	CreateTripDB(ctx context.Context, trip domain.Trip, id int64, date time.Time) (domain.Trip, error)
	RegisterPassengerDB(ctx context.Context, passanger domain.Passenger) (domain.Passenger, error)
	GetTripDB(ctx context.Context, id_trip int64) (domain.Trip, *time.Time, error)
	UpdateStateTripDB(ctx context.Context, trip domain.Trip) error
}
