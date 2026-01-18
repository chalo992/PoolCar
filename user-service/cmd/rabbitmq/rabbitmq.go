package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/chalo992/user-service/internal/domain"
	"github.com/chalo992/user-service/internal/ports"
	"github.com/rabbitmq/amqp091-go"
)

type Rabbit struct {
	RabbitConn    *amqp091.Connection
	RabbitChannel *amqp091.Channel
	RabbitName    string
}

type RabbitmqConsume struct {
	Rabbit      *Rabbit
	UserService ports.UserServices
}

func NewRabbit(address string, rabbitName string) (*Rabbit, error) {
	conn, err := amqp091.Dial(address)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		ch.Close()
		return nil, err
	}

	_, err = ch.QueueDeclare(
		rabbitName,
		true,  // durable
		false, // autoDelete
		false, // exclusive
		false,
		nil,
	)

	if err != nil {
		return nil, err
	}

	return &Rabbit{
		RabbitConn:    conn,
		RabbitChannel: ch,
		RabbitName:    rabbitName,
	}, nil
}

func NewRabbitmqConn(r *Rabbit, userService ports.UserServices) (*RabbitmqConsume, error) {

	return &RabbitmqConsume{
		Rabbit:      r,
		UserService: userService,
	}, nil
}

func (r *RabbitmqConsume) ConsumeMsgRabbit() {

	msgs, err := r.Rabbit.RabbitChannel.Consume(
		r.Rabbit.RabbitName,
		"",
		false,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Rabbitmq escuchando eventos")

	for d := range msgs {
		err := r.ProcessMsg(d.Body)
		if err != nil {
			// NACK → requeue
			_ = d.Nack(false, true)
			continue
		}
		_ = d.Ack(false)
	}
}

func (r *RabbitmqConsume) ProcessMsg(data []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
	defer cancel()
	var userPay domain.UserPayTrip
	if err := json.Unmarshal(data, &userPay); err != nil {
		return fmt.Errorf("Error decodificando el msj:", err)
	}

	switch userPay.Type {
	case "DriverTrip":
		return retry(ctx, 3, 30*time.Millisecond, func() error {
			return r.UserService.ProcessTripDriver(ctx, userPay)
		})

	case "PassengerTrip":
		return retry(ctx, 3, 30*time.Millisecond, func() error {
			return r.UserService.ProcessTripPassenger(ctx, userPay)
		})

	default:
		return fmt.Errorf("Evento desconocido")
	}
}

func retry(ctx context.Context, attempts int, delay time.Duration, fn func() error) error {
	var err error

	for i := 0; i < attempts; i++ {
		// chequea cancelación del contexto
		if ctx.Err() != nil {
			return ctx.Err()
		}

		err = fn()
		if err == nil {
			return nil
		}

		// si no es el último intento, esperamos
		if i < attempts-1 {
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}

	return err
}
