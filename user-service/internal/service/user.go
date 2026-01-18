package service

import (
	"context"
	"log"
	"time"

	"github.com/chalo992/user-service/cmd/config"
	"github.com/chalo992/user-service/internal/domain"
	"github.com/chalo992/user-service/internal/ports"
	userpb "github.com/chalo992/user-service/proto"
	vehiclepb "github.com/chalo992/vehicle-service/proto"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc"
)

type RespositoryService struct {
	Repository     ports.UserRepositories
	VehicleService vehiclepb.VehicleServiceClient
	userpb.UnimplementedUserServiceServer
}

func NewRespositoryService(r ports.UserRepositories, connVehicleService string) *RespositoryService {
	connVehicle, err := grpc.Dial(connVehicleService, grpc.WithInsecure())
	if err != nil {
		log.Fatal(err)
	}
	clientVehicle := vehiclepb.NewVehicleServiceClient(connVehicle)
	return &RespositoryService{
		Repository:     r,
		VehicleService: clientVehicle,
	}
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func (r *RespositoryService) RegisterUser(ctx context.Context, user domain.User, role string) (*domain.User, error) {

	user.Role = role

	exist, err := r.Repository.ExistEmailDB(ctx, user.Email)
	if err != nil {
		return nil, err
	}

	if exist {
		return nil, domain.ErrorExistEmail()
	}

	password, err := HashPassword(user.Password)
	if err != nil {
		return nil, err
	}

	user.Password = password

	u, err := r.Repository.RegisterUserDB(ctx, user)
	if err != nil {
		return nil, err
	}

	return u, nil
}

func (r *RespositoryService) Login(ctx context.Context, credentials domain.Login) (string, error) {

	user, err := r.Repository.GetUserEmailDB(ctx, credentials.Email)
	if err != nil {
		return "", domain.ErrorIncorrectEmailPassword()
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(credentials.Password))
	if err != nil {
		return "", domain.ErrorIncorrectEmailPassword()
	}

	token, err := generarToken(user.Id, user.Role)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (r *RespositoryService) LoadBalance(ctx context.Context, balance float64, rol string, id int64) error {
	if rol == "passenger" {
		date, err := r.Repository.LastTripUserDB(ctx, id)
		if err != nil {
			return err
		}
		//dias := int(time.Now().Sub(date).Hours() / 24)
		if date != nil && time.Since(*date) < 30*24*time.Hour { //pasaron menos de 30 dias
			err = r.Repository.LoadBalanceDB(ctx, balance, id)
			if err != nil {
				return err
			}
			return nil
		} else { //pasaron mas de 30 dias
			err = r.Repository.LoadBalanceDB(ctx, (balance/100)*90, id)
			if err != nil {
				return err
			}
			return nil
		}
	} else { //role driver
		fabricationYear, err := r.VehicleService.GetDateVehicle(ctx, &vehiclepb.IdDriver{Id: id})
		err = AnalyzeError(err)
		if err != nil {
			return err
		}

		yearsDifference := time.Now().Year() - int(fabricationYear.GetDateVehicle())
		if yearsDifference < 5 {
			err := r.Repository.LoadBalanceDB(ctx, (balance/100)*99, id)
			if err != nil {
				return err
			}
			return nil
		} else {
			err = r.Repository.LoadBalanceDB(ctx, (balance/100)*90, id)
			if err != nil {
				return err
			}
			return nil
		}
	}
}

func (r *RespositoryService) ProcessTripDriver(ctx context.Context, userPay domain.UserPayTrip) error {
	priceVehicle, err := r.VehicleService.GetBonusVehicle(ctx, &vehiclepb.IdDriver{Id: userPay.UserId})
	err = AnalyzeError(err)
	if err != nil {
		return err
	}

	err = r.Repository.UpdateBalanceAndTripDB(ctx, userPay.Amount-priceVehicle.GetBonus(), userPay.UserId, time.Now())
	if err != nil {
		return err
	}

	return nil
}

func (r *RespositoryService) ProcessTripPassenger(ctx context.Context, userPay domain.UserPayTrip) error {

	lasTrip, err := r.Repository.LastTripUserDB(ctx, userPay.UserId)
	if err != nil {
		return err
	}

	if lasTrip != nil {
		err = r.Repository.UpdateBalanceAndTripDB(ctx, userPay.Amount-500, userPay.UserId, time.Now())
		if err != nil {
			return err
		}

		return nil
	}
	err = r.Repository.UpdateBalanceAndTripDB(ctx, userPay.Amount, userPay.UserId, time.Now())
	if err != nil {
		return err
	}

	return nil
}

func generarToken(id int64, role string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":   id,
		"role": role,
		"exp":  time.Now().Add(time.Hour * 24).Unix(),
		"iat":  time.Now().Unix(),
	})

	tokenString, err := token.SignedString([]byte(config.SecretKey))
	if err != nil {
		return "", domain.ErrorToken()
	}

	return tokenString, nil
}

func AnalyzeError(err error) error {
	if err != nil {
		errService := domain.Error_gRPC_Service(err)
		if errService != nil {
			return errService
		}
		return err
	}

	return nil
}
