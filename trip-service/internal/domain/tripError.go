package domain

import (
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type TripError struct {
	Message    string
	HttpStatus int
}

func (e *TripError) Error() string {
	return e.Message
}

// Errors repository
func ErrorTripCreateDB() *TripError {
	return &TripError{
		Message:    "Error al crear el viaje",
		HttpStatus: http.StatusInternalServerError,
	}
}

func ErrorDriverAddDB() *TripError {
	return &TripError{
		Message:    "Error al crear el viaje (no se pudo añadir al conductor)",
		HttpStatus: http.StatusInternalServerError,
	}
}

func ErrorTripNotFoundDB() *TripError {
	return &TripError{
		Message:    "Viaje no encontrado",
		HttpStatus: http.StatusNotFound,
	}
}

func ErrorPassengerTripDB() *TripError {
	return &TripError{
		Message:    "Error al encontrar los pasajeros del viaje",
		HttpStatus: http.StatusNotFound,
	}
}

func ErrorRegisterPassengerDB() *TripError {
	return &TripError{
		Message:    "Error al registrar el pasajero",
		HttpStatus: http.StatusInternalServerError,
	}
}

func ErrorUpdateTripStateDB() *TripError {
	return &TripError{
		Message:    "Error al actualziar el estado del viaje",
		HttpStatus: http.StatusInternalServerError,
	}
}

// Errors service
func ErrorParseDate() *TripError {
	return &TripError{
		Message:    "Fecha Invalida, debe tener esta estructura 15/01/2024 10:30:00, donde 15/01/2024 es la fecha del viaje y 10:30:00 es la hora",
		HttpStatus: http.StatusBadRequest,
	}
}

func ErrorRegisterTripOutOfRange() *TripError {
	return &TripError{
		Message:    "Se debe registrar al viaje como mínimo dos dias antes de la fecha de dicho viaje",
		HttpStatus: http.StatusUnprocessableEntity,
	}
}

func ErrorNegativeBalance() *TripError {
	return &TripError{
		Message:    "El usuario no posee saldo positivo",
		HttpStatus: http.StatusUnprocessableEntity,
	}
}

func ErrorNotPlaces() *TripError {
	return &TripError{
		Message:    "No quedan lugares para este viaje",
		HttpStatus: http.StatusUnprocessableEntity,
	}
}

func ErrorTripProcess() *TripError {
	return &TripError{
		Message:    "Este viaje ya fue realizado",
		HttpStatus: http.StatusConflict,
	}
}

func ErrorVehicleDriver() *TripError {
	return &TripError{
		Message:    "El vehiculo no pertenece a este conductor",
		HttpStatus: http.StatusConflict,
	}
}

func ErrorPersonalized(http int, msg string) *TripError {
	return &TripError{
		Message:    msg,
		HttpStatus: http,
	}
}

func Error_gRPC_Service(err error) *TripError {
	st, ok := status.FromError(err)
	if ok {
		return nil
	}
	switch st.Code() {
	case codes.Internal:
		return ErrorPersonalized(http.StatusInternalServerError, st.Message())

	default:
		return nil
	}
}
