package domain

import "time"

type User struct {
	Id         int64      `json:"id"`
	Name       string     `json:"name"`
	Role       string     `json:"role"`
	Balance    float64    `json:"balance"`
	LastTravel *time.Time `json:"last_travel"`
	Email      string     `json:"email"`
	Password   string     `json:"password"`
	CreatedAt  time.Time  `json:"created"`
}

type UserPayTrip struct {
	UserId int64   `json:"user_id"`
	Amount float64 `json:"amount"`
	Type   string  `json:"type"`
}

type LoadBalance struct {
	Balance float64 `json:"balance"`
}
