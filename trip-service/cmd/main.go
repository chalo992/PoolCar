package main

import (
	"log"

	"github.com/chalo992/trip-service/cmd/application"
	"github.com/chalo992/trip-service/cmd/config"
	"github.com/chalo992/trip-service/cmd/rabbitmq"
)

func main() {
	config.Config()
	r, err := rabbitmq.NewRabbit(config.ConfRabbit.Address, config.ConfRabbit.Name)
	if err != nil {
		log.Fatal(err)
	}
	defer r.RabbitChannel.Close()
	defer r.RabbitConn.Close()
	s := application.NewServer(":8082", ":50052", ":50051")
	err = s.StartServer(r)
	if err != nil {
		log.Fatal(err)
	}
}
