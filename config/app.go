package config

import (
	"database/sql"
	"fmt"
	"jonathangunawan30/recipe-hub/internal/delivery/http"
	"jonathangunawan30/recipe-hub/internal/delivery/http/handler"
	repository_impl "jonathangunawan30/recipe-hub/internal/repository/impl"
	service_impl "jonathangunawan30/recipe-hub/internal/service/impl"
	netHttp "net/http"

	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func Bootstrap(config *viper.Viper, log *logrus.Logger, db *sql.DB, validate *validator.Validate) {
	userRepository := repository_impl.NewUserRepository(log)
	recipeRepository := repository_impl.NewRecipeRepository(log)
	ingredientRepository := repository_impl.NewIngredientRepository(log)

	userService := service_impl.NewUserService(log, db, validate, userRepository)
	recipeService := service_impl.NewRecipeService(log, db, validate, recipeRepository, ingredientRepository)

	userHandler := handler.NewUserHandler(log, userService)
	recipeHandler := handler.NewRecipeHandler(log, recipeService)

	router := http.NewRouter(userHandler, recipeHandler, log, config)

	port := config.GetInt("APP_PORT")
	if port == 0 {
		port = 3000
	}

	address := fmt.Sprintf(":%d", port)
	log.Infof("Server started at %s", address)
	err := netHttp.ListenAndServe(address, router)
	if err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
