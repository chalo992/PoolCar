package service

import (
	"context"

	vehiclepb "github.com/chalo992/vehicle-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (v *RepositoryVehicle) GetVehicleCapacity(ctx context.Context, idRequest *vehiclepb.IdVehicleRequest) (*vehiclepb.VehicleCapacityResponse, error) {

	cant, err := v.Repository.GetCapacityVehicleDB(ctx, idRequest.GetId())
	if err != nil {
		return nil, status.Errorf(
			codes.Internal,
			"Error al obtener la capacidad del vehiculo",
		)
	}

	return &vehiclepb.VehicleCapacityResponse{Capacity: cant}, nil
}

func (v *RepositoryVehicle) GetDateVehicle(ctx context.Context, driver_id *vehiclepb.IdDriver) (*vehiclepb.VehicleYearResponse, error) {
	date, err := v.Repository.GetDateVehicleDB(ctx, driver_id.GetId())
	if err != nil {
		return nil, status.Errorf(
			codes.Internal,
			"Error al obtener el año de fabricación del vehiculo",
		)
	}

	return &vehiclepb.VehicleYearResponse{DateVehicle: date}, nil
}

func (v *RepositoryVehicle) GetBonusVehicle(ctx context.Context, driver_id *vehiclepb.IdDriver) (*vehiclepb.VehicleBonusResponse, error) {

	vehiclePrice, err := v.Repository.GetPriceVehicleDB(ctx, driver_id.GetId())
	if err != nil {
		return nil, status.Errorf(
			codes.Internal,
			"Error al obtener el bono de descuento según el precio del vehiculo",
		)
	}

	return &vehiclepb.VehicleBonusResponse{Bonus: (vehiclePrice / 100) * 0.1}, nil
}

func (v *RepositoryVehicle) GetIdDriver(ctx context.Context, id *vehiclepb.IdVehicleRequest) (*vehiclepb.IdDriver, error) {

	driver_id, err := v.Repository.GetIdDriverDB(ctx, id.GetId())
	if err != nil {
		return nil, status.Errorf(
			codes.Internal,
			"Error al obtener el id del conductor",
		)
	}

	return &vehiclepb.IdDriver{Id: driver_id}, nil
}
