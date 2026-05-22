package repository

import (
	"context"
	"database/sql"
	"jonathangunawan30/recipe-hub/internal/model"
)

type RecipeRepository interface {
	Save(ctx context.Context, tx *sql.Tx, recipe *model.Recipe) (*model.Recipe, error)
	GetAll(ctx context.Context, tx *sql.Tx) ([]*model.Recipe, error)
	GetAllByUserID(ctx context.Context, tx *sql.Tx, userID int) ([]*model.Recipe, error)
	GetDetail(ctx context.Context, tx *sql.Tx, recipeID int) (*model.Recipe, error)
	Update(ctx context.Context, tx *sql.Tx, recipe *model.Recipe) (*model.Recipe, error)
	Delete(ctx context.Context, tx *sql.Tx, recipeID int) error
}
