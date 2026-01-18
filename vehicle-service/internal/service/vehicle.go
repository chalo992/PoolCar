package service

import (
	"context"

	"github.com/chalo992/vehicle-service/internal/domain"
	"github.com/chalo992/vehicle-service/internal/ports"
	vehiclepb "github.com/chalo992/vehicle-service/proto"
)

type RepositoryVehicle struct {
	Repository ports.VehicleRepository
	vehiclepb.UnimplementedVehicleServiceServer
}

func NewRepositoryVehicle(r ports.VehicleRepository) *RepositoryVehicle {
	return &RepositoryVehicle{Repository: r}
}

func (v *RepositoryVehicle) CreateVehicle(ctx context.Context, vehicle *domain.Vehicle, driver_id int64) (*domain.Vehicle, error) {
	if vehicle.Capacity > 5 {
		return nil, domain.ErrorCapacity()
	}
	vehicle.DriverId = driver_id

	vehicle, err := v.Repository.CreateVehicleDB(ctx, vehicle)
	if err != nil {
		return nil, err
	}

	return vehicle, nil
}
