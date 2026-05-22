package model

type Recipe struct {
	ID          int
	UserID      int
	Name        string
	Description string
	Ingredient  []*Ingredient
}
