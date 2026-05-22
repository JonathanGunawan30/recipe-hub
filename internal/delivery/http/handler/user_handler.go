package handler

import (
	"errors"
	"jonathangunawan30/recipe-hub/internal/entity/request"
	errors2 "jonathangunawan30/recipe-hub/internal/error"
	"jonathangunawan30/recipe-hub/internal/helper"
	"jonathangunawan30/recipe-hub/internal/service"
	"net/http"

	"github.com/julienschmidt/httprouter"
	"github.com/sirupsen/logrus"
)

type UserHandler struct {
	log         *logrus.Logger
	userService service.UserService
}

func NewUserHandler(log *logrus.Logger, userService service.UserService) *UserHandler {
	return &UserHandler{log: log, userService: userService}
}

func (u *UserHandler) Register(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	userRequest := &request.UserRegisterRequest{}
	err := helper.ReadFromRequestBody(r, userRequest)
	if err != nil {
		u.log.Errorf("failed to decode request body: %v", err)
		helper.WriteJSON(u.log, w, http.StatusBadRequest, helper.WrapResponse(http.StatusBadRequest, err.Error(), nil))
		return
	}

	userResponse, err := u.userService.Register(r.Context(), userRequest)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, errors2.ErrValidation) {
			status = http.StatusBadRequest
		}
		helper.WriteJSON(u.log, w, status, helper.WrapResponse(status, err.Error(), nil))
		return
	}

	helper.WriteJSON(u.log, w, http.StatusCreated, helper.WrapResponse(http.StatusCreated, "Created", userResponse))
}

func (u *UserHandler) GetAll(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
	userResponses, err := u.userService.GetAll(r.Context())
	if err != nil {
		status := http.StatusInternalServerError
		helper.WriteJSON(u.log, w, status, helper.WrapResponse(status, err.Error(), nil))
		return
	}

	helper.WriteJSON(u.log, w, http.StatusOK, helper.WrapResponse(http.StatusOK, "OK", userResponses))
}
