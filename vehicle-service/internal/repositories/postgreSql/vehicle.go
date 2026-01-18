package postgreSql

import (
	"context"
	"fmt"

	"github.com/chalo992/vehicle-service/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PoolDbRepository struct {
	PoolDB *pgxpool.Pool
}

func NewPoolDbRepository(p *pgxpool.Pool) *PoolDbRepository {
	return &PoolDbRepository{PoolDB: p}
}

func (p PoolDbRepository) CreateVehicleDB(ctx context.Context, vehicle *domain.Vehicle) (*domain.Vehicle, error) {
	query := `
		INSERT INTO vehicles (driver_id, description, capacity, fabrication_year, market_value)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, driver_id, description, capacity, fabrication_year, market_value
	`

	var v domain.Vehicle

	err := p.PoolDB.QueryRow(
		ctx,
		query,
		vehicle.DriverId,
		vehicle.Description,
		vehicle.Capacity,
		vehicle.FabricationYear,
		vehicle.MarketValue,
	).Scan(
		&v.Id,
		&v.DriverId,
		&v.Description,
		&v.Capacity,
		&v.FabricationYear,
		&v.MarketValue,
	)

	if err != nil {
		fmt.Println(err)
		return nil, domain.ErrorVehicleCreateDB()
	}

	return &v, nil
}

func (p *PoolDbRepository) GetCapacityVehicleDB(ctx context.Context, id int64) (int32, error) {
	query := `
		SELECT capacity FROM vehicles WHERE id = $1
	`

	var capacity int32

	err := p.PoolDB.QueryRow(
		ctx,
		query,
		id,
	).Scan(
		&capacity,
	)

	if err != nil {
		return 0, err
	}

	return capacity, nil
}

func (p *PoolDbRepository) GetDateVehicleDB(ctx context.Context, driver_id int64) (int64, error) {
	query := `SELECT fabrication_year FROM vehicles WHERE driver_id = $1`
	var fabricationYear int64
	err := p.PoolDB.QueryRow(
		ctx,
		query,
		driver_id,
	).Scan(&fabricationYear)
	if err != nil {
		return 0, err
	}

	return fabricationYear, nil
}

func (p *PoolDbRepository) GetPriceVehicleDB(ctx context.Context, driver_id int64) (float64, error) {
	query := `SELECT market_value FROM vehicles WHERE driver_id = $1`
	var priceVehicle float64

	err := p.PoolDB.QueryRow(
		ctx,
		query,
		driver_id,
	).Scan(&priceVehicle)

	if err != nil {
		return 0, err
	}

	return priceVehicle, nil
}

func (p *PoolDbRepository) GetIdDriverDB(ctx context.Context, vehicle_id int64) (int64, error) {
	query := `SELECT driver_id FROM vehicles WHERE id = $1`
	var driver_id int64

	err := p.PoolDB.QueryRow(
		ctx,
		query,
		vehicle_id,
	).Scan(&driver_id)

	if err != nil {
		return 0, err
	}

	return driver_id, nil
}
