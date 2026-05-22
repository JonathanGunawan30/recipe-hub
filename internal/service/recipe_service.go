package service

import (
	"context"
	"jonathangunawan30/recipe-hub/internal/entity/request"
	"jonathangunawan30/recipe-hub/internal/entity/response"
)

type RecipeService interface {
	Create(ctx context.Context, request *request.RecipeCreateRequest) (*response.RecipeResponse, error)
	GetAll(ctx context.Context) ([]*response.RecipeResponse, error)
	GetDetail(ctx context.Context, recipeID int) (*response.RecipeResponse, error)
	Update(ctx context.Context, request *request.RecipeUpdateRequest) (*response.RecipeResponse, error)
	Delete(ctx context.Context, recipeID, userID int) error
}
