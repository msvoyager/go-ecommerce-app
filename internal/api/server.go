package api

import (
	"go-ecommmerce-app/config"

	"github.com/gofiber/fiber/v3"
)

func StartServer(config config.AppConfig) {
	app := fiber.New() 

	app.Listen(config.ServerPort)
}