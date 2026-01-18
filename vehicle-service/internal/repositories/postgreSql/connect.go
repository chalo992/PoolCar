package postgreSql

import (
	"context"
	"fmt"
	"time"

	"github.com/chalo992/vehicle-service/cmd/config"
	"github.com/golang-migrate/migrate/v4"
	"github.com/jackc/pgx/v5/pgxpool"

	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func ConnectDB() (*pgxpool.Pool, error) {

	config := config.ConfigDB
	dns := fmt.Sprintf("postgres://%v:%v@%v:%v/%v?sslmode=disable", config.DB_User, config.Password, config.Host, config.Port, config.DB_Name)
	configPool, err := pgxpool.ParseConfig(dns)
	if err != nil {
		return nil, err
	}

	configPool.MaxConns = 25
	configPool.MinConns = 10
	configPool.MaxConnLifetime = time.Minute * 5

	pool, err := pgxpool.NewWithConfig(context.Background(), configPool)
	if err != nil {
		return nil, err
	}

	err = RunMigrations(dns)
	if err != nil {
		return nil, err
	}

	fmt.Println("Se obtuvo el pool a la db")
	return pool, nil
}

func RunMigrations(connString string) error {
	m, err := migrate.New(
		"file://internal/repositories/postgreSql/migrations",
		connString,
	)
	if err != nil {
		return err
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		fmt.Println("entra")
		return err
	}

	return nil
}
