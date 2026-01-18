package domain

type Trip struct {
	Id          int64       `json:"id"`
	Origin      string      `json:"origin"`
	Destination string      `json:"destination"`
	TotalCost   float32     `json:"total_cost"`
	VehicleId   int64       `json:"vehicle_id"`
	TripDate    string      `json:"trip_date"` // ejemplo de como debe venir desder el cliente: 15/01/2024 10:30:00
	Passengers  []Passenger `json:"pasangers"`
	State       string      `json:"state"`
}

type Passenger struct {
	TripId      int64 `json:"trip_id"`
	PassengerId int64 `json:"passanger_id"`
}

type PayTrip struct {
	UserId int64   `json:"user_id"`
	Amount float32 `json:"amount"`
	Type   string  `json:"type"`
}
