package main

import (
	"go-fiber-app/database"
	"go-fiber-app/handler"
	"go-fiber-app/models"
	"go-fiber-app/repository"
	"go-fiber-app/routes"
	"go-fiber-app/usecase"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2"
)

func main() {
    app := fiber.New()
	database.ConnectDB()
	database.DB.AutoMigrate(&models.User{})
	repo:= repository.NewUserRepository(database.DB)
	usecase := usecase.NewUserUsecase(repo)
	handler:= handler.NewUserHandler(usecase)
	api := app.Group("/api")
	app.Use(cors.New(cors.Config{
    AllowOrigins:     "http://localhost:5174,https://app.example.com",
    AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
    AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
    ExposeHeaders:    "Content-Length",
    AllowCredentials: true, // butuh jika kirim cookies/credentials
    MaxAge:           600,  // cache preflight 10 menit
  }))
	routes.UserRoutes(api, handler)
    app.Get("/", func(c *fiber.Ctx) error {
        return c.SendString("Hello Fiber 🚀")
    })

    app.Listen(":3000")
}
