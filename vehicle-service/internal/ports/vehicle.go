package ports

import (
	"context"

	"github.com/chalo992/vehicle-service/internal/domain"
)

type VehicleService interface {
	CreateVehicle(ctx context.Context, vehicle *domain.Vehicle, driver_id int64) (*domain.Vehicle, error)
}

type VehicleRepository interface {
	CreateVehicleDB(ctx context.Context, vehicle *domain.Vehicle) (*domain.Vehicle, error)
	GetCapacityVehicleDB(ctx context.Context, id int64) (int32, error)
	GetDateVehicleDB(ctx context.Context, driver_id int64) (int64, error)
	GetPriceVehicleDB(ctx context.Context, driver_id int64) (float64, error)
	GetIdDriverDB(ctx context.Context, vehicle_id int64) (int64, error)
}
