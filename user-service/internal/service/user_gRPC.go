package service

import (
	"context"

	userpb "github.com/chalo992/user-service/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (r *RespositoryService) GetUserBalance(ctx context.Context, idRequest *userpb.IdUserRequest) (*userpb.BalanceResponse, error) {

	balance, err := r.Repository.GetBalanceDB(ctx, idRequest.GetId())
	if err != nil {
		return nil, status.Errorf(
			codes.Internal,
			"No se pudo obtener el saldo del usuario solicitado",
		)
	}

	return &userpb.BalanceResponse{Balance: balance >= 0}, nil
}
