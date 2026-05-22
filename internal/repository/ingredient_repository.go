package repository

import (
	"context"
	"database/sql"
	"jonathangunawan30/recipe-hub/internal/model"
)

type IngredientRepository interface {
	Save(ctx context.Context, tx *sql.Tx, ingredient *model.Ingredient) (*model.Ingredient, error)
	GetAll(ctx context.Context, tx *sql.Tx) ([]*model.Ingredient, error)
	GetAllByRecipeID(ctx context.Context, tx *sql.Tx, recipeID int) ([]*model.Ingredient, error)
	DeleteByRecipeID(ctx context.Context, tx *sql.Tx, recipeID int) error
}
