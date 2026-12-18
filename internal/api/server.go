package api

import (
	"go-ecommmerce-app/config"

	"github.com/gofiber/fiber/v3"
)

func StartServer(config config.AppConfig) {
	app := fiber.New()
	app.Get("/help", func(c fiber.Ctx) error {
		return c.SendStatus(200)
	})
	app.Listen(config.ServerPort)
}
