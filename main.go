package main

import (
	"go-ecommmerce-app/config"
	"go-ecommmerce-app/internal/api"
	"log"

)



func main() {
	cfg, err := config.SetupEnv()

	if err != nil {
		log.Fatalf("The config file is not loaded properly %v", err)
	}

	api.StartServer(cfg)	
}
