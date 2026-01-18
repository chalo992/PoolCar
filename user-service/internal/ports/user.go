package ports

import (
	"context"
	"time"

	"github.com/chalo992/user-service/internal/domain"
)

type UserServices interface {
	RegisterUser(ctx context.Context, user domain.User, role string) (*domain.User, error)
	Login(ctx context.Context, credentials domain.Login) (string, error)
	LoadBalance(ctx context.Context, balance float64, rol string, id int64) error
	ProcessTripDriver(ctx context.Context, driver domain.UserPayTrip) error
	ProcessTripPassenger(ctx context.Context, driver domain.UserPayTrip) error
}

type UserRepositories interface {
	ExistEmailDB(ctx context.Context, email string) (bool, error)
	RegisterUserDB(ctx context.Context, user domain.User) (*domain.User, error)
	GetBalanceDB(ctx context.Context, id int64) (float64, error)
	LoadBalanceDB(ctx context.Context, cant float64, id int64) error
	UpdateBalanceAndTripDB(ctx context.Context, cant float64, id int64, trip time.Time) error
	LastTripUserDB(ctx context.Context, user_id int64) (*time.Time, error)
	GetUserEmailDB(ctx context.Context, email string) (domain.User, error)
}
