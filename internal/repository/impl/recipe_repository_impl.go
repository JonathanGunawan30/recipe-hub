package impl

import (
	"context"
	"database/sql"
	errors "jonathangunawan30/recipe-hub/internal/error"
	"jonathangunawan30/recipe-hub/internal/model"
	"jonathangunawan30/recipe-hub/internal/repository"

	"github.com/sirupsen/logrus"
)

type RecipeRepositoryImpl struct {
	log *logrus.Logger
}

func NewRecipeRepository(log *logrus.Logger) repository.RecipeRepository {
	return &RecipeRepositoryImpl{log: log}
}

func (r *RecipeRepositoryImpl) Save(ctx context.Context, tx *sql.Tx, recipe *model.Recipe) (*model.Recipe, error) {
	query := "INSERT INTO recipes (user_id, name, description) VALUES (?,?,?)"

	result, err := tx.ExecContext(ctx, query, recipe.UserID, recipe.Name, recipe.Description)
	if err != nil {
		r.log.Errorf("failed to exec context: %v", err)
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		r.log.Errorf("failed to get last insert id: %v", err)
		return nil, err
	}

	recipe.ID = int(id)

	return recipe, nil
}

func (r *RecipeRepositoryImpl) GetAll(ctx context.Context, tx *sql.Tx) ([]*model.Recipe, error) {
	query := "SELECT id, user_id, name, description FROM recipes"

	rows, err := tx.QueryContext(ctx, query)
	if err != nil {
		r.log.Errorf("failed to query context: %v", err)
		return nil, err
	}
	defer rows.Close()

	var recipes []*model.Recipe
	for rows.Next() {
		recipe := &model.Recipe{}
		err = rows.Scan(&recipe.ID, &recipe.UserID, &recipe.Name, &recipe.Description)
		if err != nil {
			r.log.Errorf("failed to scan a row: %v", err)
			return nil, err
		}
		recipes = append(recipes, recipe)
	}
	return recipes, nil
}

func (r *RecipeRepositoryImpl) GetAllByUserID(ctx context.Context, tx *sql.Tx, userID int) ([]*model.Recipe, error) {
	query := "SELECT id, user_id, name, description FROM recipes WHERE user_id = ?"

	rows, err := tx.QueryContext(ctx, query, userID)
	if err != nil {
		r.log.Errorf("failed to query context: %v", err)
		return nil, err
	}
	defer rows.Close()

	var recipes []*model.Recipe
	for rows.Next() {
		recipe := &model.Recipe{}
		err = rows.Scan(&recipe.ID, &recipe.UserID, &recipe.Name, &recipe.Description)
		if err != nil {
			r.log.Errorf("failed to scan a row: %v", err)
			return nil, err
		}
		recipes = append(recipes, recipe)
	}
	return recipes, nil
}

func (r *RecipeRepositoryImpl) GetDetail(ctx context.Context, tx *sql.Tx, recipeID int) (*model.Recipe, error) {
	query := "SELECT id, user_id, name, description FROM recipes WHERE id = ?"

	rows, err := tx.QueryContext(ctx, query, recipeID)
	if err != nil {
		r.log.Errorf("failed to query context: %v", err)
		return nil, err
	}
	defer rows.Close()

	var recipe *model.Recipe
	for rows.Next() {
		recipe = &model.Recipe{}
		err = rows.Scan(&recipe.ID, &recipe.UserID, &recipe.Name, &recipe.Description)
		if err != nil {
			r.log.Errorf("failed to scan a row: %v", err)
			return nil, err
		}
		return recipe, nil
	}

	if recipe == nil {
		return nil, errors.RecipeNotFound
	}

	return recipe, nil
}

func (r *RecipeRepositoryImpl) Update(ctx context.Context, tx *sql.Tx, recipe *model.Recipe) (*model.Recipe, error) {
	query := "UPDATE recipes SET name = ?, description = ? WHERE id = ?"

	result, err := tx.ExecContext(ctx, query, recipe.Name, recipe.Description, recipe.ID)
	if err != nil {
		r.log.Errorf("failed to exec context: %v", err)
		return nil, err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		r.log.Errorf("failed to get rows affected: %v", err)
		return nil, err
	}

	if affected == 0 {
		return nil, errors.RecipeNotFound
	}

	detail, err := r.GetDetail(ctx, tx, recipe.ID)
	if err != nil {
		r.log.Errorf("failed to get recipe detail")
		return nil, err
	}

	recipe.UserID = detail.UserID

	return recipe, nil
}

func (r *RecipeRepositoryImpl) Delete(ctx context.Context, tx *sql.Tx, recipeID int) error {
	query := "DELETE FROM recipes WHERE id = ?"

	result, err := tx.ExecContext(ctx, query, recipeID)
	if err != nil {
		r.log.Errorf("failed to exec context: %v", err)
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		r.log.Errorf("failed to get rows affected: %v", err)
		return err
	}

	if affected == 0 {
		return errors.RecipeNotFound
	}

	return nil
}
