package iface

import (
	"context"
	"did-app/internal/dto"
	"did-app/internal/model"
)

type UserIface interface {
	CreateUser(ctx context.Context, req *dto.CreateUserRequest) (*model.User, error)
	GetUserByID(ctx context.Context, id uint) (*model.User, error)
	GetAllUsers(ctx context.Context) ([]model.User, error)
	UpdateUser(ctx context.Context, id uint, req *dto.UpdateUserRequest) (*model.User, error)
	DeleteUser(ctx context.Context, id uint) error
}
