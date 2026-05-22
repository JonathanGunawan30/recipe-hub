package request

type RecipeUpdateRequest struct {
	ID          int                  `json:"id" validate:"required"`
	UserID      int                  `json:"user_id" validate:"required"`
	Name        string               `json:"name" validate:"required,max=200,min=1"`
	Description string               `json:"description" validate:"required"`
	Ingredients []*IngredientRequest `json:"ingredients" validate:"required,min=1,dive"`
}
