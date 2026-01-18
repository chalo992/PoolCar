package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/chalo992/user-service/internal/domain"
	"github.com/chalo992/user-service/internal/ports"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
)

type ServiceUser struct {
	ServiceUser ports.UserServices
}

func NewServicesUser(s ports.UserServices) *ServiceUser {
	return &ServiceUser{ServiceUser: s}
}

func (u *ServiceUser) CreateUserPassenger(c echo.Context) error {
	return u.CreateUser(c, "passenger")
}

func (u *ServiceUser) CreateUserDriver(c echo.Context) error {
	return u.CreateUser(c, "driver")
}

func (u *ServiceUser) CreateUser(c echo.Context, role string) error {
	var user domain.User
	if err := c.Bind(&user); err != nil {
		return &echo.HTTPError{Message: "JSON inválido", Code: http.StatusBadRequest}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	us, err := u.ServiceUser.RegisterUser(ctx, user, role)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, echo.Map{
		"message": "Usuario creado correctamente",
		"data":    us,
	})
}

func (u *ServiceUser) Login(c echo.Context) error {

	var credentials domain.Login
	if err := c.Bind(&credentials); err != nil {
		return &echo.HTTPError{Message: "JSON inválido", Code: http.StatusBadRequest}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	token, err := u.ServiceUser.Login(ctx, credentials)
	if err != nil {
		return err
	}

	return c.JSON(http.StatusCreated, echo.Map{
		"message": "Usuario logueado correctamente",
		"data":    token,
	})
}

func (u *ServiceUser) LoadBalanceUser(c echo.Context) error {

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var balance domain.LoadBalance
	if err := c.Bind(&balance); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, echo.Map{
			"message": "JSON inválido",
		})
	}

	err := u.ServiceUser.LoadBalance(ctx, balance.Balance, getRolUser(c), getIdUser(c))
	if err != nil {
		return err
	}

	return c.JSON(http.StatusOK, echo.Map{
		"message": "Saldo cargado correctamente en la cuenta",
	})
}

func getRolUser(c echo.Context) string {
	user := c.Get("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	role := claims["role"].(string)
	return role
}

func getIdUser(c echo.Context) int64 {
	user := c.Get("user").(*jwt.Token)
	claims := user.Claims.(jwt.MapClaims)
	id := claims["id"].(float64)
	return int64(id)
}
