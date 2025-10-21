package routes

import (
	"github.com/gofiber/fiber/v2"
	"go-fiber-app/handler"
)

func UserRoutes(router fiber.Router, h *handler.UserHandler) {
	user := router.Group("/users")
	user.Get("/", h.GetAll)
	user.Get("/:id", h.GetByID)
	user.Post("/", h.Create)
	user.Put("/:id", h.Update)
	user.Delete("/:id", h.Delete)
}
