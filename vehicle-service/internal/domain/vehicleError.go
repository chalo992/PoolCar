package domain

import (
	"net/http"
)

type VehicleError struct {
	Message    string
	HttpStatus int
}

func (e *VehicleError) Error() string {
	return e.Message
}

// Errors repository
func ErrorVehicleCreateDB() *VehicleError {
	return &VehicleError{
		Message:    "Error al registrar el vehiculo",
		HttpStatus: http.StatusInternalServerError,
	}
}

// Error service
func ErrorCapacity() *VehicleError {
	return &VehicleError{
		Message:    "La capacidad del vehiculo no debe superar los 5",
		HttpStatus: http.StatusUnprocessableEntity,
	}
}
