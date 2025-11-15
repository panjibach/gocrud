package routes

import (
	"crudprojectgo/app/services"
	"crudprojectgo/middleware"

	"github.com/gofiber/fiber/v2"
)

func PekerjaanRoutes(app *fiber.App, service *services.PekerjaanService) {
	r := app.Group("/api/v1/pekerjaan")

	r.Get("/trash", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), service.GetTrash)
	r.Get("/filter", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), service.GetByFilter)
	r.Get("/", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), service.GetAll)
	r.Get("/:id", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), service.GetByID)
	r.Get("/alumni/:alumni_id", middleware.AuthRequired(), middleware.RoleOnly("admin"), service.GetByAlumniID)

	r.Post("/", middleware.AuthRequired(), middleware.AdminOnly(), service.Create)
	r.Put("/:id", middleware.AuthRequired(), middleware.AdminOnly(), service.Update)
	r.Put("/restore/:id", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), service.Restore)
	r.Put("/softdel/:id", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), service.SoftDelete)
	r.Delete("/harddel/:id", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), service.HardDelete)
}
