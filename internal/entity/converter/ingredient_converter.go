package converter

import (
	"jonathangunawan30/recipe-hub/internal/entity/response"
	"jonathangunawan30/recipe-hub/internal/model"
)

func ToIngredientResponse(ingredient *model.Ingredient) *response.IngredientResponse {
	return &response.IngredientResponse{
		Name:     ingredient.Name,
		Quantity: ingredient.Quantity,
	}
}

func ToIngredientResponses(ingredients []*model.Ingredient) []*response.IngredientResponse {
	var ingredient []*response.IngredientResponse
	for _, value := range ingredients {
		ingredient = append(ingredient, ToIngredientResponse(value))
	}
	return ingredient
}
