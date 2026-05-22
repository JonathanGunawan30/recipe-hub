package request

type RecipeCreateRequest struct {
	UserID      int                  `json:"user_id" validate:"required"`
	Name        string               `json:"name" validate:"required,max=200,min=1"`
	Description string               `json:"description" validate:"required"`
	Ingredients []*IngredientRequest `json:"ingredients" validate:"required,min=1,dive"`
}
