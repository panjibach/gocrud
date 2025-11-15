package config

import (
	"crudprojectgo/middleware"
	"crudprojectgo/routes/mongo"
	"crudprojectgo/routes/psql"
	"crudprojectgo/routes"
	"log"
	"os"

	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(app *fiber.App, s *ServiceContainer) {
	app.Use(middleware.SanitizeMiddleware)

	mongo.AlumniMongoRoutes(app, s.Alumni)
	mongo.PekerjaanMongoRoutes(app, s.Pekerjaan)
	mongo.FileUploadRoutes(app, s.FileUpload)
	psql.AlumniRoutes(app, s.Alumni)
	psql.PekerjaanRoutes(app,s.Pekerjaan)
	routes.RegisterAll(app,
        s.Alumni,
        s.Pekerjaan,
        s.FileUpload,
        s.Users,
        s.Auth,
    )
}

func StartServer(app *fiber.App) {
	ensureUploadDirs([]string{
		"./uploads/foto",
		"./uploads/sertifikat",
	})

	const addr = "127.0.0.1:3000"
	log.Printf("Server berjalan di http://%s", addr)
	log.Fatal(app.Listen(addr))
}

func ensureUploadDirs(paths []string) {
	for _, p := range paths {
		if err := os.MkdirAll(p, os.ModePerm); err != nil {
			log.Fatalf("Gagal membuat direktori upload: %v", err)
		}
	}
}