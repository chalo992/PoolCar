package router

import (
	"github.com/chalo992/user-service/cmd/config"
	"github.com/chalo992/user-service/cmd/handlers"
	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
)

func RoutesUser(u *handlers.ServiceUser, r *echo.Echo) {
	api := r.Group("/api")
	user := api.Group("/user")

	user.POST("/registerPassanger", u.CreateUserPassenger)
	user.POST("/registerDriver", u.CreateUserDriver)
	user.POST("/login", u.Login)
	balance := user.Group("/balance")
	balance.Use(echojwt.JWT([]byte(config.SecretKey)))
	balance.PATCH("/load", u.LoadBalanceUser)
}
