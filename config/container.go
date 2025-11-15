package config

import (
	"database/sql"
	"crudprojectgo/app/repository"


	psqlRepo "crudprojectgo/app/repository/psql"
	mongoRepo "crudprojectgo/app/repository/mongo"
	"crudprojectgo/app/services"

	mongoDriver "go.mongodb.org/mongo-driver/mongo"
)

type RepositoryContainer struct {
    Alumni         	repository.AlumniRepository
	AlumniMongo		repository.AlumniRepository
    Pekerjaan      	repository.PekerjaanRepository
    PekerjaanMongo 	repository.PekerjaanRepository
    Auth           	repository.AuthRepository
    Users          	repository.UsersRepository
    FileRepo       	repository.FileRepository
}

type ServiceContainer struct {
	Alumni         *services.AlumniService
	Pekerjaan      *services.PekerjaanService      // PostgreSQL + mongo
	Auth           *services.AuthServices
	Users          *services.UsersService
	FileUpload     *services.FileServiceMongo
}

func InitRepositories(db *sql.DB, mongo *mongoDriver.Database) *RepositoryContainer {
	return &RepositoryContainer{
		Alumni:         psqlRepo.NewAlumniRepository(db),
		Pekerjaan:      psqlRepo.NewPekerjaanRepository(db),
		PekerjaanMongo: mongoRepo.NewPekerjaanMongoRepository(
			mongo.Collection("pekerjaan_alumni"),
			mongo.Collection("alumni"),
		),
		Auth:           psqlRepo.NewAuthRepository(db),
		Users:          psqlRepo.NewUsersRepository(db),
		FileRepo:       mongoRepo.NewFileRepository(mongo),
	}
}

func InitServices(r *RepositoryContainer) *ServiceContainer {
	return &ServiceContainer{
		Alumni:         services.NewAlumniService(r.Alumni),
		Pekerjaan:      services.NewPekerjaanService(r.Pekerjaan,r.PekerjaanMongo, r.Alumni),
		Auth:           services.NewAuthServices(r.Auth),
		Users:          services.NewUsersService(r.Users),
		FileUpload:     services.NewFileServiceMongo(r.FileRepo),
	}
}
	