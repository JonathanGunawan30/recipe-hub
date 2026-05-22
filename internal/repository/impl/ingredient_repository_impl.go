package impl

import (
	"context"
	"database/sql"
	errors "jonathangunawan30/recipe-hub/internal/error"
	"jonathangunawan30/recipe-hub/internal/model"
	"jonathangunawan30/recipe-hub/internal/repository"

	"github.com/sirupsen/logrus"
)

type IngredientRepositoryImpl struct {
	log *logrus.Logger
}

func NewIngredientRepository(log *logrus.Logger) repository.IngredientRepository {
	return &IngredientRepositoryImpl{log: log}
}

func (i *IngredientRepositoryImpl) Save(ctx context.Context, tx *sql.Tx, ingredient *model.Ingredient) (*model.Ingredient, error) {
	query := "INSERT INTO ingredients (recipe_id, name, quantity) VALUES (?,?,?)"

	result, err := tx.ExecContext(ctx, query, ingredient.RecipeID, ingredient.Name, ingredient.Quantity)
	if err != nil {
		i.log.Errorf("failed to exec context: %v", err)
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		i.log.Errorf("failed to get last insert id: %v", err)
		return nil, err
	}

	ingredient.ID = int(id)

	return ingredient, nil
}

func (i *IngredientRepositoryImpl) GetAll(ctx context.Context, tx *sql.Tx) ([]*model.Ingredient, error) {
	query := "SELECT id, recipe_id, name, quantity FROM ingredients"

	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		i.log.Errorf("failed to query context: %v", err)
		return nil, err
	}
	defer rows.Close()
	var ingredients []*model.Ingredient
	for rows.Next() {
		ingredient := &model.Ingredient{}
		err = rows.Scan(&ingredient.ID, &ingredient.RecipeID, &ingredient.Name, &ingredient.Quantity)
		if err != nil {
			i.log.Errorf("failed to scan a row: %v", err)
			return nil, err
		}

		ingredients = append(ingredients, ingredient)
	}
	return ingredients, nil
}

func (i *IngredientRepositoryImpl) GetAllByRecipeID(ctx context.Context, tx *sql.Tx, recipeID int) ([]*model.Ingredient, error) {
	query := "SELECT id, recipe_id, name, quantity FROM ingredients WHERE recipe_id = ?"

	rows, err := tx.QueryContext(ctx, query, recipeID)
	if err != nil {
		i.log.Errorf("failed to query context: %v", err)
		return nil, err
	}
	defer rows.Close()
	var ingredients []*model.Ingredient
	for rows.Next() {
		ingredient := &model.Ingredient{}
		err = rows.Scan(&ingredient.ID, &ingredient.RecipeID, &ingredient.Name, &ingredient.Quantity)
		if err != nil {
			i.log.Errorf("failed to scan a row: %v", err)
			return nil, err
		}

		ingredients = append(ingredients, ingredient)
	}
	if ingredients == nil {
		return nil, errors.RecipeNotFound
	}

	return ingredients, nil
}

func (i *IngredientRepositoryImpl) DeleteByRecipeID(ctx context.Context, tx *sql.Tx, recipeID int) error {
	query := "DELETE FROM ingredients WHERE recipe_id = ?"

	result, err := tx.ExecContext(ctx, query, recipeID)
	if err != nil {
		i.log.Errorf("failed to exec context: %v", err)
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		i.log.Errorf("failed to get rows affected: %v", err)
		return err
	}

	if affected == 0 {
		return errors.RecipeNotFound
	}

	return nil
}
