package http

import (
	"jonathangunawan30/recipe-hub/internal/delivery/http/handler"
	"jonathangunawan30/recipe-hub/internal/delivery/http/middleware"

	"github.com/julienschmidt/httprouter"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func NewRouter(userHandler *handler.UserHandler, recipeHandler *handler.RecipeHandler, log *logrus.Logger, config *viper.Viper) *httprouter.Router {
	router := httprouter.New()

	router.POST("/api/users", middleware.AuthMiddleware(log, config, userHandler.Register))
	router.GET("/api/users", middleware.AuthMiddleware(log, config, userHandler.GetAll))

	router.GET("/api/recipes", middleware.AuthMiddleware(log, config, recipeHandler.GetAll))
	router.POST("/api/recipes", middleware.AuthMiddleware(log, config, recipeHandler.Create))
	router.GET("/api/recipes/:recipeID", middleware.AuthMiddleware(log, config, recipeHandler.GetDetail))
	router.PUT("/api/recipes/:recipeID", middleware.AuthMiddleware(log, config, recipeHandler.Update))
	router.DELETE("/api/recipes/:recipeID", middleware.AuthMiddleware(log, config, recipeHandler.Delete))

	return router
}
