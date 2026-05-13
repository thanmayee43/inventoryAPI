package routes

import (
	"design.com/tpounjula/inventory/handlers"
	"design.com/tpounjula/inventory/middlewares"
	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App) {

	publicRoutes := app.Group("/api/v1")

	publicRoutes.Post("/signup", handlers.SignUpHandler)
	publicRoutes.Post("/login", handlers.LoginHandler)

	privateRoutes := app.Group("/api/v1", middlewares.CreateMiddleware())

	privateRoutes.Get("/items", handlers.GetAllItemsHandler)
	privateRoutes.Get("/items/:id", handlers.GetItemByIDHandler)
	privateRoutes.Post("/items", handlers.CreateItemHandler)
	privateRoutes.Put("/items/:id", handlers.UpdateItemHandler)
	privateRoutes.Delete("/items/:id", handlers.DeleteItemHandler)
}
