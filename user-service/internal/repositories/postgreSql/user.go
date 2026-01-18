package postgreSql

import (
	"context"
	"time"

	"github.com/chalo992/user-service/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PoolDB struct {
	Pool *pgxpool.Pool
}

func NewPoolDB(p *pgxpool.Pool) *PoolDB {
	return &PoolDB{Pool: p}
}

func (p *PoolDB) RegisterUserDB(ctx context.Context, user domain.User) (*domain.User, error) {

	query := `
		INSERT INTO users (name, email, password, role)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, email, role, balance, created_at
	`

	var created domain.User

	err := p.Pool.QueryRow(
		ctx,
		query,
		user.Name,
		user.Email,
		user.Password,
		user.Role,
	).Scan(
		&created.Id,
		&created.Name,
		&created.Email,
		&created.Role,
		&created.Balance,
		&created.CreatedAt,
	)

	if err != nil {
		return nil, domain.ErrorUserCreateDB()
	}

	return &created, nil
}

func (p *PoolDB) ExistEmailDB(ctx context.Context, email string) (bool, error) {
	exists := false
	err := p.Pool.QueryRow(
		ctx,
		"SELECT EXISTS (SELECT 1 FROM users WHERE email = $1)",
		email,
	).Scan(&exists)
	if err != nil {
		return exists, err
	}

	if exists {
		return exists, nil
	}

	return exists, nil
}

func (p *PoolDB) GetBalanceDB(ctx context.Context, id int64) (float64, error) {

	query := `SELECT balance FROM users WHERE id = $1`
	var balance float64
	err := p.Pool.QueryRow(
		ctx,
		query,
		id,
	).Scan(&balance)

	if err != nil {
		return 0, err
	}

	return balance, nil
}

func (p *PoolDB) LoadBalanceDB(ctx context.Context, balance float64, id int64) error {
	query := `UPDATE users SET balance = balance + $1 WHERE id = $2`
	_, err := p.Pool.Exec(
		ctx,
		query,
		balance,
		id,
	)

	if err != nil {
		return domain.ErrorLoadBalanceDB()
	}

	return nil
}

func (p *PoolDB) UpdateBalanceAndTripDB(ctx context.Context, balance float64, id int64, trip time.Time) error {
	query := `UPDATE users SET balance = balance - $1, last_trip = $2  WHERE id = $3`
	_, err := p.Pool.Exec(
		ctx,
		query,
		balance,
		trip,
		id,
	)

	if err != nil {
		return domain.ErrorUpdateBalanceAndTripDB()
	}

	return nil
}

func (p *PoolDB) LastTripUserDB(ctx context.Context, user_id int64) (*time.Time, error) {
	query := `SELECT last_trip FROM users WHERE id = $1`
	var lastTrip *time.Time

	err := p.Pool.QueryRow(
		ctx,
		query,
		user_id,
	).Scan(&lastTrip)

	if err != nil {
		return nil, domain.ErrorLastTripUserDB()
	}

	return lastTrip, nil
}

func (p *PoolDB) GetUserEmailDB(ctx context.Context, email string) (domain.User, error) {
	query := `SELECT id, name, email, role, balance, last_trip, password FROM users WHERE email = $1`
	var user domain.User

	err := p.Pool.QueryRow(
		ctx,
		query,
		email,
	).Scan(&user.Id, &user.Name, &user.Email, &user.Role, &user.Balance, &user.LastTravel, &user.Password)

	if err != nil {
		return user, domain.ErrorGetUserEmailDB()
	}

	return user, nil
}
