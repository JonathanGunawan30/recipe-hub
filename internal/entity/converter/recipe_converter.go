package converter

import (
	"jonathangunawan30/recipe-hub/internal/entity/response"
	"jonathangunawan30/recipe-hub/internal/model"
)

func ToRecipeResponse(recipe *model.Recipe, ingredients []*model.Ingredient) *response.RecipeResponse {
	return &response.RecipeResponse{
		ID:          recipe.ID,
		UserID:      recipe.UserID,
		Name:        recipe.Name,
		Description: recipe.Description,
		Ingredients: ToIngredientResponses(ingredients),
	}
}

func ToRecipeResponses(recipes []*model.Recipe) []*response.RecipeResponse {
	var recipe []*response.RecipeResponse
	for _, value := range recipes {
		recipe = append(recipe, ToRecipeResponse(value, value.Ingredient))
	}
	return recipe
}
