package request

type UserRegisterRequest struct {
	Name     string `json:"name" validate:"required,max=200,min=1"`
	Email    string `json:"email" validate:"required,email,max=255,min=1"`
	Password string `json:"password" validate:"required,max=255,min=1"`
}
