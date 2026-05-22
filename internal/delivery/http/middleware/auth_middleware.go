package middleware

import (
	"jonathangunawan30/recipe-hub/internal/helper"
	"net/http"

	"github.com/julienschmidt/httprouter"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func AuthMiddleware(log *logrus.Logger, config *viper.Viper, next httprouter.Handle) httprouter.Handle {
	return func(w http.ResponseWriter, r *http.Request, params httprouter.Params) {
		apiKey := r.Header.Get("X-API-Key")
		secretKey := config.GetString("X_API_KEY")

		if apiKey != secretKey {
			log.Warnf("Unauthorized access attempt with API Key: %s", apiKey)
			helper.WriteJSON(log, w, http.StatusUnauthorized, helper.WrapResponse(http.StatusUnauthorized, "Unauthorized", nil))
			return
		}

		next(w, r, params)
	}
}
