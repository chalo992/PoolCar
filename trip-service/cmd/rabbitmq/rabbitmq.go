package rabbitmq

import "github.com/rabbitmq/amqp091-go"

type Rabbit struct {
	RabbitConn      *amqp091.Connection
	RabbitChannel   *amqp091.Channel
	RabbitNameQueue string
}

func NewRabbit(addressRabbit, rabbitName string) (*Rabbit, error) {
	rabbitConn, rabbitChannel, err := conncectRabbitmq(addressRabbit, rabbitName)
	if err != nil {
		return nil, err
	}
	return &Rabbit{
		RabbitConn:      rabbitConn,
		RabbitChannel:   rabbitChannel,
		RabbitNameQueue: rabbitName,
	}, nil
}

func conncectRabbitmq(address, rabbitName string) (*amqp091.Connection, *amqp091.Channel, error) {
	conn, err := amqp091.Dial(address)
	if err != nil {
		return nil, nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, nil, err
	}

	return conn, ch, nil
}
