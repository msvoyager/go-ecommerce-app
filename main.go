package main

import (
	"go-ecommmerce-app/config"
	"go-ecommmerce-app/internal/api"
	"log"

	// "github.com/gofiber/fiber/v3"
)



func main() {

	
	cfg, err := config.SetupEnv()

	if err != nil {
		log.Fatalf("The config file is not loaded properly %v", err)
	}

	api.StartServer(cfg)	
}
