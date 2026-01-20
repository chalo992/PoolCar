package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type ConfigDatabase struct {
	Host     string
	DB_User  string
	DB_Name  string
	Password string
	Port     string
}

type ConfigRabbit struct {
	Address string
	Name    string
}

var SecretKey string
var ConfigDB ConfigDatabase
var ConfRabbit ConfigRabbit

func Config() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal(err)
	}

	ConfigDB.DB_Name = os.Getenv("DB_NAME")
	ConfigDB.DB_User = os.Getenv("DB_USER")
	ConfigDB.Host = os.Getenv("DB_HOST")
	ConfigDB.Password = os.Getenv("DB_PASSWORD")
	ConfigDB.Port = os.Getenv("DB_PORT")
	SecretKey = os.Getenv("SECRET")
	ConfRabbit.Name = os.Getenv("RABBIT_NAME")
	ConfRabbit.Address = os.Getenv("RABBIT_ADDRESS")
}
