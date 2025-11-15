package routes

import (
	"crudprojectgo/app/services"
	"crudprojectgo/middleware"

	"github.com/gofiber/fiber/v2"
)

func RegisterAll(app *fiber.App, alumni *services.AlumniService, pekerjaan *services.PekerjaanService, fileUpload *services.FileServiceMongo, users *services.UsersService, auth *services.AuthServices,) {
	
	authRoute := app.Group("/auth")
	authRoute.Post("/login", auth.Login)
	authRoute.Post("/register", auth.Register)
	authRoute.Post("/logout", auth.Logout)


	usersRoute := app.Group("/users")
	usersRoute.Get("/", users.GetUsers)


	v1Alumni := app.Group("/api/v1/alumni")
	v1Alumni.Get("/", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), alumni.GetAll)
	v1Alumni.Get("/all", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), alumni.GetAllByFilter)
	v1Alumni.Get("/:id", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), alumni.GetByID)
	v1Alumni.Post("/", middleware.AuthRequired(), middleware.AdminOnly(), alumni.Create)
	v1Alumni.Put("/:id", middleware.AuthRequired(), middleware.AdminOnly(), alumni.Update)
	v1Alumni.Delete("/:id", middleware.AuthRequired(), middleware.AdminOnly(), alumni.Delete)


	v1Job := app.Group("/api/v1/pekerjaan")
	v1Job.Get("/trash", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), pekerjaan.GetTrash)
	v1Job.Get("/filter", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), pekerjaan.GetByFilter)
	v1Job.Get("/", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), pekerjaan.GetAll)
	v1Job.Get("/:id", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), pekerjaan.GetByID)
	v1Job.Get("/alumni/:alumni_id", middleware.AuthRequired(), middleware.RoleOnly("admin"), pekerjaan.GetByAlumniID)
	v1Job.Post("/", middleware.AuthRequired(), middleware.AdminOnly(), pekerjaan.Create)
	v1Job.Put("/:id", middleware.AuthRequired(), middleware.AdminOnly(), pekerjaan.Update)
	v1Job.Put("/softdel/:id", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), pekerjaan.SoftDelete)
	v1Job.Put("/restore/:id", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), pekerjaan.Restore)
	v1Job.Delete("/harddel/:id", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), pekerjaan.HardDelete)


	v2Alumni := app.Group("/api/v2/alumni")
	v2Alumni.Get("/", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), alumni.GetAll)
	v2Alumni.Get("/all", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), alumni.GetAllByFilter)
	v2Alumni.Get("/:id", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), alumni.GetByID)
	v2Alumni.Post("/", middleware.AuthRequired(), middleware.AdminOnly(), alumni.Create)
	v2Alumni.Put("/:id", middleware.AuthRequired(), middleware.AdminOnly(), alumni.Update)
	v2Alumni.Delete("/:id", middleware.AuthRequired(), middleware.AdminOnly(), alumni.Delete)

	v2Job := app.Group("/api/v2/pekerjaan")
	v2Job.Get("/", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), pekerjaan.GetAll)
	v2Job.Get("/:id", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), pekerjaan.GetByID)
	v2Job.Get("/alumni/:alumni_id", middleware.AuthRequired(), middleware.RoleOnly("admin"), pekerjaan.GetByAlumniID)
	v2Job.Post("/", middleware.AuthRequired(), middleware.AdminOnly(), pekerjaan.Create)
	v2Job.Put("/:id", middleware.AuthRequired(), middleware.AdminOnly(), pekerjaan.Update)
	v2Job.Put("/softdel/:id", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), pekerjaan.SoftDelete)
	v2Job.Put("/restore/:id", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), pekerjaan.Restore)
	v2Job.Delete("/harddel/:id", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), pekerjaan.HardDelete)
	v2Job.Get("/trash", middleware.AuthRequired(), pekerjaan.GetTrash)
	v2Job.Get("/filter", middleware.AuthRequired(), pekerjaan.GetByFilter)

	v2Files := app.Group("/api/v2/files")
	v2Files.Post("/foto/:user_id", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), fileUpload.UploadFoto)
	v2Files.Post("/sertifikat/:user_id", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), fileUpload.UploadSertifikat)
	v2Files.Get("/", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), fileUpload.GetAllFiles)
	v2Files.Get("/:id", middleware.AuthRequired(), middleware.RoleOnly("admin", "user"), fileUpload.GetFileByID)
	v2Files.Delete("/:id", middleware.AuthRequired(), middleware.AdminOnly(), fileUpload.DeleteFile)
}
