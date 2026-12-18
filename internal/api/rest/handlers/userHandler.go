package handlers

import (
	"go-ecommmerce-app/internal/api/rest"
	"net/http"

	"github.com/gofiber/fiber/v3"
)


type UserHandler struct {

}

func SetupUserRoutes(rh *rest.RestHandler) {
	
	app := rh.App

}

func (h *UserHandler) Register(c fiber.Ctx) error {
	return c.Status(http.StatusOK).JSON(&fiber.Map{
		"message" : "registered",
	})
}