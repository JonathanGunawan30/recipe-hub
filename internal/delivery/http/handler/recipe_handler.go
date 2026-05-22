package handler

import (
	"errors"
	"jonathangunawan30/recipe-hub/internal/entity/request"
	errors2 "jonathangunawan30/recipe-hub/internal/error"
	"jonathangunawan30/recipe-hub/internal/helper"
	"jonathangunawan30/recipe-hub/internal/service"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
	"github.com/sirupsen/logrus"
)

type RecipeHandler struct {
	log           *logrus.Logger
	recipeService service.RecipeService
}

func NewRecipeHandler(log *logrus.Logger, recipeService service.RecipeService) *RecipeHandler {
	return &RecipeHandler{log: log, recipeService: recipeService}
}

func (r *RecipeHandler) Create(w http.ResponseWriter, hr *http.Request, params httprouter.Params) {
	recipeRequest := &request.RecipeCreateRequest{}
	err := helper.ReadFromRequestBody(hr, recipeRequest)
	if err != nil {
		r.log.Errorf("failed to decode request body: %v", err)
		helper.WriteJSON(r.log, w, http.StatusBadRequest, helper.WrapResponse(http.StatusBadGateway, err.Error(), nil))
		return
	}

	userID, err := strconv.Atoi(hr.Header.Get("X-User-ID"))
	if err != nil {
		helper.WriteJSON(r.log, w, http.StatusBadRequest, helper.WrapResponse(http.StatusBadRequest, "Invalid user id", nil))
		return
	}

	recipeRequest.UserID = userID

	recipeResponse, err := r.recipeService.Create(hr.Context(), recipeRequest)
	if err != nil {
		status := http.StatusInternalServerError
		helper.WriteJSON(r.log, w, status, helper.WrapResponse(status, err.Error(), nil))
		return
	}

	helper.WriteJSON(r.log, w, http.StatusCreated, helper.WrapResponse(http.StatusCreated, "Created", recipeResponse))
}

func (r *RecipeHandler) GetAll(w http.ResponseWriter, hr *http.Request, params httprouter.Params) {
	recipeResponses, err := r.recipeService.GetAll(hr.Context())
	if err != nil {
		status := http.StatusInternalServerError
		helper.WriteJSON(r.log, w, status, helper.WrapResponse(status, err.Error(), nil))
		return
	}

	helper.WriteJSON(r.log, w, http.StatusOK, helper.WrapResponse(http.StatusOK, "OK", recipeResponses))
}

func (r *RecipeHandler) GetDetail(w http.ResponseWriter, hr *http.Request, params httprouter.Params) {
	recipeID, err := strconv.Atoi(params.ByName("recipeID"))
	if err != nil {
		r.log.Errorf("invalid recipe id: %v", err)
		helper.WriteJSON(r.log, w, http.StatusBadRequest, helper.WrapResponse(http.StatusBadRequest, "Invalid recipe id", nil))
		return
	}

	recipeResponse, err := r.recipeService.GetDetail(hr.Context(), recipeID)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, errors2.RecipeNotFound) {
			status = http.StatusNotFound
		}

		helper.WriteJSON(r.log, w, status, helper.WrapResponse(status, err.Error(), nil))
		return
	}

	helper.WriteJSON(r.log, w, http.StatusOK, helper.WrapResponse(http.StatusOK, "OK", recipeResponse))
}
func (r *RecipeHandler) Update(w http.ResponseWriter, hr *http.Request, params httprouter.Params) {
	recipeID, err := strconv.Atoi(params.ByName("recipeID"))
	if err != nil {
		r.log.Errorf("invalid recipe id: %v", err)
		helper.WriteJSON(r.log, w, http.StatusBadRequest, helper.WrapResponse(http.StatusBadRequest, "Invalid recipe id", nil))
		return
	}

	recipeRequest := &request.RecipeUpdateRequest{}
	err = helper.ReadFromRequestBody(hr, recipeRequest)
	if err != nil {
		r.log.Errorf("failed to decode request body: %v", err)
		helper.WriteJSON(r.log, w, http.StatusBadRequest, helper.WrapResponse(http.StatusBadRequest, err.Error(), nil))
		return
	}

	userID, err := strconv.Atoi(hr.Header.Get("X-User-ID"))
	if err != nil {
		helper.WriteJSON(r.log, w, http.StatusBadRequest, helper.WrapResponse(http.StatusBadRequest, "Invalid user id", nil))
		return
	}

	recipeRequest.UserID = userID
	recipeRequest.ID = recipeID

	recipeUpdateResponse, err := r.recipeService.Update(hr.Context(), recipeRequest)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, errors2.RecipeNotFound) {
			status = http.StatusNotFound
		} else if errors.Is(err, errors2.ErrForbidden) {
			status = http.StatusForbidden
		} else if errors.Is(err, errors2.ErrValidation) {
			status = http.StatusBadRequest
		}

		helper.WriteJSON(r.log, w, status, helper.WrapResponse(status, err.Error(), nil))
		return
	}

	helper.WriteJSON(r.log, w, http.StatusOK, helper.WrapResponse(http.StatusOK, "OK", recipeUpdateResponse))
}
func (r *RecipeHandler) Delete(w http.ResponseWriter, hr *http.Request, params httprouter.Params) {
	recipeID, err := strconv.Atoi(params.ByName("recipeID"))
	if err != nil {
		r.log.Errorf("invalid recipe id: %v", err)
		helper.WriteJSON(r.log, w, http.StatusBadRequest, helper.WrapResponse(http.StatusBadRequest, "Invalid recipe id", nil))
		return
	}

	userID, err := strconv.Atoi(hr.Header.Get("X-User-ID"))
	if err != nil {
		helper.WriteJSON(r.log, w, http.StatusBadRequest, helper.WrapResponse(http.StatusBadRequest, "Invalid user id", nil))
		return
	}

	err = r.recipeService.Delete(hr.Context(), recipeID, userID)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, errors2.RecipeNotFound) {
			status = http.StatusNotFound
		} else if errors.Is(err, errors2.ErrForbidden) {
			status = http.StatusForbidden
		}

		helper.WriteJSON(r.log, w, status, helper.WrapResponse(status, err.Error(), nil))
		return
	}

	helper.WriteJSON(r.log, w, http.StatusOK, helper.WrapResponse(http.StatusOK, "OK", nil))
}
