package domain

type Vehicle struct {
	Id              int64   `json:"id"`
	DriverId        int64   `json:"driver_id"`
	Description     string  `json:"description"`
	Capacity        int32   `json:"capacity"`
	FabricationYear int64   `json:"fabrication_year"`
	MarketValue     float64 `json:"market_value"`
}
