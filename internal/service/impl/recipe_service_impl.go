package impl

import (
	"context"
	"database/sql"
	"fmt"
	"jonathangunawan30/recipe-hub/internal/entity/converter"
	"jonathangunawan30/recipe-hub/internal/entity/request"
	"jonathangunawan30/recipe-hub/internal/entity/response"
	errors "jonathangunawan30/recipe-hub/internal/error"
	"jonathangunawan30/recipe-hub/internal/helper"
	"jonathangunawan30/recipe-hub/internal/model"
	"jonathangunawan30/recipe-hub/internal/repository"
	"jonathangunawan30/recipe-hub/internal/service"

	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
)

type RecipeServiceImpl struct {
	log                  *logrus.Logger
	db                   *sql.DB
	validate             *validator.Validate
	recipeRepository     repository.RecipeRepository
	ingredientRepository repository.IngredientRepository
}

func NewRecipeService(log *logrus.Logger, db *sql.DB, validate *validator.Validate, recipeRepository repository.RecipeRepository, ingredientRepository repository.IngredientRepository) service.RecipeService {
	return &RecipeServiceImpl{log: log, db: db, validate: validate, recipeRepository: recipeRepository, ingredientRepository: ingredientRepository}
}

func (r *RecipeServiceImpl) Create(ctx context.Context, request *request.RecipeCreateRequest) (*response.RecipeResponse, error) {
	if err := r.validate.Struct(request); err != nil {
		return nil, fmt.Errorf("%w: %s", errors.ErrValidation, err.Error())
	}

	tx, err := r.db.Begin()
	if err != nil {
		r.log.Errorf("failed to begin db tx: %v", err)
		return nil, err
	}
	defer helper.CommitOrRollback(tx, &err)

	recipe := &model.Recipe{
		UserID:      request.UserID,
		Name:        request.Name,
		Description: request.Description,
	}

	recipe, err = r.recipeRepository.Save(ctx, tx, recipe)
	if err != nil {
		return nil, err
	}

	var ingredients []*model.Ingredient
	for _, value := range request.Ingredients {
		ingredient := &model.Ingredient{
			RecipeID: recipe.ID,
			Name:     value.Name,
			Quantity: value.Quantity,
		}
		ingredient, err = r.ingredientRepository.Save(ctx, tx, ingredient)
		if err != nil {
			return nil, err
		}
		ingredients = append(ingredients, ingredient)
	}

	return converter.ToRecipeResponse(recipe, ingredients), nil
}

func (r *RecipeServiceImpl) GetAll(ctx context.Context) ([]*response.RecipeResponse, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		r.log.Errorf("failed to begin db tx: %v", err)
		return nil, err
	}
	defer helper.CommitOrRollback(tx, &err)

	// N+1 query problem: 1 query for recipes + N queries for ingredients
	recipes, err := r.recipeRepository.GetAll(ctx, tx)
	if err != nil {
		return nil, err
	}

	for i := range recipes {
		recipes[i].Ingredient, err = r.ingredientRepository.GetAllByRecipeID(ctx, tx, recipes[i].ID)
		if err != nil {
			return nil, err
		}
	}

	return converter.ToRecipeResponses(recipes), nil
}

func (r *RecipeServiceImpl) GetDetail(ctx context.Context, recipeID int) (*response.RecipeResponse, error) {
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		r.log.Errorf("failed to begin db tx: %v", err)
		return nil, err
	}
	defer helper.CommitOrRollback(tx, &err)

	recipe, err := r.recipeRepository.GetDetail(ctx, tx, recipeID)
	if err != nil {
		return nil, err
	}

	ingredients, err := r.ingredientRepository.GetAllByRecipeID(ctx, tx, recipe.ID)
	if err != nil {
		return nil, err
	}

	return converter.ToRecipeResponse(recipe, ingredients), nil
}

func (r *RecipeServiceImpl) Update(ctx context.Context, request *request.RecipeUpdateRequest) (*response.RecipeResponse, error) {
	if err := r.validate.Struct(request); err != nil {
		return nil, fmt.Errorf("%w: %s", errors.ErrValidation, err.Error())
	}

	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer helper.CommitOrRollback(tx, &err)

	recipe, err := r.recipeRepository.GetDetail(ctx, tx, request.ID)
	if err != nil {
		return nil, err
	}

	if recipe.UserID != request.UserID {
		return nil, errors.ErrForbidden
	}

	recipe.Name = request.Name
	recipe.Description = request.Description

	recipe, err = r.recipeRepository.Update(ctx, tx, recipe)
	if err != nil {
		return nil, err
	}

	err = r.ingredientRepository.DeleteByRecipeID(ctx, tx, recipe.ID)
	if err != nil {
		return nil, err
	}
	var ingredients []*model.Ingredient
	for _, value := range request.Ingredients {
		ingredient := &model.Ingredient{
			RecipeID: recipe.ID,
			Name:     value.Name,
			Quantity: value.Quantity,
		}

		ingredient, err = r.ingredientRepository.Save(ctx, tx, ingredient)
		if err != nil {
			return nil, err
		}
		ingredients = append(ingredients, ingredient)
	}

	return converter.ToRecipeResponse(recipe, ingredients), nil
}

func (r *RecipeServiceImpl) Delete(ctx context.Context, recipeID, userID int) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer helper.CommitOrRollback(tx, &err)

	recipe, err := r.recipeRepository.GetDetail(ctx, tx, recipeID)
	if err != nil {
		return err
	}

	if userID != recipe.UserID {
		return errors.ErrForbidden
	}

	return r.recipeRepository.Delete(ctx, tx, recipeID)
}
