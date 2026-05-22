package service

import (
	"context"
	"jonathangunawan30/recipe-hub/internal/entity/request"
	"jonathangunawan30/recipe-hub/internal/entity/response"
)

type UserService interface {
	Register(ctx context.Context, request *request.UserRegisterRequest) (*response.UserResponse, error)
	GetAll(ctx context.Context) ([]*response.UserResponse, error)
}
