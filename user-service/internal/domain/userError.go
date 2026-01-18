package domain

import (
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UserError struct {
	Message    string
	HttpStatus int
}

func (e *UserError) Error() string {
	return e.Message
}

// Errors repository
func ErrorUserCreateDB() *UserError {
	return &UserError{
		Message:    "Error al registrar el usuario",
		HttpStatus: http.StatusInternalServerError,
	}
}

func ErrorLasttripUserDB() *UserError {
	return &UserError{
		Message:    "Error al obtener el último viaje del usuario",
		HttpStatus: http.StatusInternalServerError,
	}
}

func ErrorLoadBalanceDB() *UserError {
	return &UserError{
		Message:    "Error al cargar el saldo al usuario",
		HttpStatus: http.StatusInternalServerError,
	}
}

func ErrorUpdateBalanceAndTripDB() *UserError {
	return &UserError{
		Message:    "Error al actualziar el saldo y el viaje del usuario",
		HttpStatus: http.StatusInternalServerError,
	}
}

func ErrorLastTripUserDB() *UserError {
	return &UserError{
		Message:    "Error al obtener el último viaje del usuario",
		HttpStatus: http.StatusInternalServerError,
	}
}

func ErrorGetUserEmailDB() *UserError {
	return &UserError{
		Message:    "Error al obtener el usuario por email",
		HttpStatus: http.StatusInternalServerError,
	}
}

// Errors service
func ErrorExistEmail() *UserError {
	return &UserError{
		Message:    "El email ya se encuentra registrado",
		HttpStatus: http.StatusConflict,
	}
}

func ErrorIncorrectEmailPassword() *UserError {
	return &UserError{
		Message:    "Email o contraseña incorrecta",
		HttpStatus: http.StatusUnauthorized,
	}
}

func ErrorToken() *UserError {
	return &UserError{
		Message:    "Error al generar el token",
		HttpStatus: http.StatusInternalServerError,
	}
}

func ErrorPersonalized(http int, msg string) *UserError {
	return &UserError{
		Message:    msg,
		HttpStatus: http,
	}
}

func Error_gRPC_Service(err error) *UserError {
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
