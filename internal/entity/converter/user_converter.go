package converter

import (
	"jonathangunawan30/recipe-hub/internal/entity/response"
	"jonathangunawan30/recipe-hub/internal/model"
)

func ToUserResponse(user *model.User) *response.UserResponse {
	return &response.UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}
}

func ToUserResponses(users []*model.User) []*response.UserResponse {
	var responses []*response.UserResponse
	for _, value := range users {
		responses = append(responses, ToUserResponse(value))
	}
	return responses
}
