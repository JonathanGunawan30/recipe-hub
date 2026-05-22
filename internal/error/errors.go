package errors

import "errors"

var (
	RecipeNotFound = errors.New("recipe not found")
	ErrValidation  = errors.New("validation error")
	ErrForbidden   = errors.New("forbidden")
)
