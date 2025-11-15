package routes

import (
	"crudprojectgo/app/services"
	"crudprojectgo/middleware"
	"github.com/gofiber/fiber/v2"
)

func AlumniMongoRoutes(app *fiber.App, service *services.AlumniService) {
	alumni := app.Group("/api/v2/alumni")

	alumni.Get("/", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), service.GetAll)
	alumni.Get("/all", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), service.GetAllByFilter)
	alumni.Get("/:id", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), service.GetByID)
	alumni.Post("/", middleware.AuthRequired(), middleware.AdminOnly(), service.Create)
	alumni.Put("/:id", middleware.AuthRequired(), middleware.AdminOnly(), service.Update)
	alumni.Delete("/:id", middleware.AuthRequired(), middleware.AdminOnly(), service.Delete)
}
