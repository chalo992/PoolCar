package main

import (
	"log"

	"github.com/chalo992/vehicle-service/cmd/application"
	"github.com/chalo992/vehicle-service/cmd/config"
)

func main() {
	config.Config()
	app := application.NewApp(":8081", ":50051")
	err := app.StartServer()
	if err != nil {
		log.Fatal(err)
	}
}
