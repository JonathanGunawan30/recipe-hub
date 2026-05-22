package response

type RecipeResponse struct {
	ID          int                   `json:"id"`
	UserID      int                   `json:"user_id"`
	Name        string                `json:"name"`
	Description string                `json:"description"`
	Ingredients []*IngredientResponse `json:"ingredients"`
}
