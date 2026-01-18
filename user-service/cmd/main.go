package main

import (
	"log"

	"github.com/chalo992/user-service/cmd/application"
	"github.com/chalo992/user-service/cmd/config"
)

func main() {
	config.Config()
	connVehicleService := ":50051"
	app, r, err := application.NewServer(":8080", ":50052", connVehicleService, config.ConfRabbit.Address, config.ConfRabbit.Name)
	if err != nil {
		log.Fatal(err)
	}
	defer r.RabbitChannel.Close()
	defer r.RabbitConn.Close()
	err = app.StartServer(r)
	if err != nil {
		log.Fatal(err)
	}
}
