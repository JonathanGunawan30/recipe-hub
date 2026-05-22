package helper

import "jonathangunawan30/recipe-hub/internal/entity/response"

func WrapResponse(code int, status string, data any) response.Response {
	return response.Response{
		Code:   code,
		Status: status,
		Data:   data,
	}
}
