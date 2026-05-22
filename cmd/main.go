package main

import (
	"jonathangunawan30/recipe-hub/config"
)

func main() {
	viperConfig := config.NewConfig()
	log := config.NewLogger(viperConfig)
	db := config.NewDatabase(viperConfig, log)
	defer func() {
		err := db.Close()
		if err != nil {
			log.Errorf("failed to close database: %v", err)
		}
	}()

	validate := config.NewValidator()

	config.Bootstrap(viperConfig, log, db, validate)
}
