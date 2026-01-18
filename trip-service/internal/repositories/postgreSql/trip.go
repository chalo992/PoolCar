package postgreSql

import (
	"context"
	"errors"
	"time"

	"github.com/chalo992/trip-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RepositoryTrip struct {
	PoolDB *pgxpool.Pool
}

func NewRepostoryTrip(p *pgxpool.Pool) *RepositoryTrip {
	return &RepositoryTrip{PoolDB: p}
}

func (r *RepositoryTrip) CreateTripDB(ctx context.Context, trip domain.Trip, userID int64, date time.Time) (domain.Trip, error) {

	tx, err := r.PoolDB.Begin(ctx)
	if err != nil {
		return domain.Trip{}, err
	}
	defer tx.Rollback(ctx)

	// Insert trip
	var tripID int64
	err = tx.QueryRow(ctx, `
		INSERT INTO trips (origin, destination, trip_date, vehicle_id, total_cost, state)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`, trip.Origin, trip.Destination, date, trip.VehicleId, trip.TotalCost, trip.State).Scan(&tripID)

	if err != nil {
		return domain.Trip{}, domain.ErrorTripCreateDB()
	}

	// Insert passenger
	_, err = tx.Exec(ctx, `
			INSERT INTO trip_passengers (trip_id, user_id)
			VALUES ($1, $2)
		`, tripID, userID)

	if err != nil {
		return domain.Trip{}, domain.ErrorDriverAddDB()
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Trip{}, err
	}

	trip.Id = tripID
	return trip, nil
}

func (p *RepositoryTrip) GetTripDB(ctx context.Context, id int64) (domain.Trip, *time.Time, error) {

	query := `SELECT id, origin, destination, vehicle_id, trip_date, total_cost, state FROM trips WHERE id = $1`
	var trip domain.Trip
	var date time.Time
	err := p.PoolDB.QueryRow(
		ctx,
		query,
		id,
	).Scan(&trip.Id, &trip.Origin, &trip.Destination, &trip.VehicleId, &date, &trip.TotalCost, &trip.State)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Trip{}, nil, domain.ErrorTripNotFoundDB()
		}
		return domain.Trip{}, nil, err
	}

	query = `SELECT trip_id, user_id FROM trip_passengers WHERE trip_id = $1`
	rows, err := p.PoolDB.Query(
		ctx,
		query,
		id)
	if err != nil {
		return domain.Trip{}, nil, domain.ErrorPassengerTripDB()
	}
	defer rows.Close()

	var passengers []domain.Passenger
	for rows.Next() {
		var p domain.Passenger
		if err := rows.Scan(&p.TripId, &p.PassengerId); err != nil {
			return domain.Trip{}, nil, err
		}
		passengers = append(passengers, p)
	}

	if err := rows.Err(); err != nil {
		return domain.Trip{}, nil, err
	}

	trip.Passengers = passengers
	return trip, &date, nil
}

func (p *RepositoryTrip) RegisterPassengerDB(ctx context.Context, passenger domain.Passenger) (domain.Passenger, error) {
	query := `INSERT INTO trip_passengers(trip_id, user_id) VALUES ($1, $2)`

	_, err := p.PoolDB.Exec(ctx, query,
		passenger.TripId,
		passenger.PassengerId,
	)
	if err != nil {
		return domain.Passenger{}, domain.ErrorRegisterPassengerDB()
	}

	return passenger, nil
}

func (p *RepositoryTrip) UpdateStateTripDB(ctx context.Context, trip domain.Trip) error {
	query := `UPDATE trips SET state = $1 WHERE id = $2`
	_, err := p.PoolDB.Exec(
		ctx,
		query,
		trip.State,
		trip.Id,
	)

	if err != nil {
		return domain.ErrorUpdateTripStateDB()
	}

	return nil
}
