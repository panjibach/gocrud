package repository

import "crudprojectgo/app/models"

type AlumniRepository interface {
    GetAll() ([]models.Alumni, error)
    GetByID(id int) (*models.Alumni, error)
    Create(req *models.CreateAlumni) (*models.Alumni, error)
    Update(id int, req *models.UpdateAlumni) (*models.Alumni, error)
    Delete(id int) error

    GetByFilter(search, sortBy, order string, limit, offset int) ([]models.FilterAlumni, error)
    CountAlumniRepo(search string) (int, error)
}

type PekerjaanRepository interface {
    GetAll() ([]models.Pekerjaan, error)
    GetByID(id int) (*models.Pekerjaan, error)
    GetByAlumniID(alumniID int) ([]models.Pekerjaan, error)
    Create(req *models.CreatePekerjaanRequest) (*models.Pekerjaan, error)
    Update(id int, req *models.UpdatePekerjaanRequest) (*models.Pekerjaan, error)

    SoftDelete(id int) error
    Restore(id int) error
    HardDelete(id int) error
    GetTrash(role string, userID int) ([]models.PekerjaanTrash, error)
    CheckOwnership(pekerjaanID int, userID int) (bool, error)

    GetByFilter(filter models.FilterPekerjaan, limit, offset int, sort, order string) ([]models.Pekerjaan, error)
    CountByFilter(filter models.FilterPekerjaan) (int, error)
}

type AuthRepository interface {
	GetUserByUsernameOrEmail(identifier string) (models.Users, string, error)
	CheckUserExist(username, email string) (bool, error)
	CreateUser(username, email, passwordHash string) (models.Users, error)
	CreateUserWithRole(username, email, passwordHash, role string) (models.Users, error)
}

type FileRepository interface {
	Create(file *models.File) error
	FindAll() ([]models.File, error)
	FindByID(id string) (*models.File, error)
	Update(id string, update models.FileUpdate) error
	Delete(id string) error
}

type UsersRepository interface {
	GetUsersRepo(search string, sortBy, order string, page, limit, offset int) ([]models.FilterUsers, error)
	CountUsersRepo(search string) (int, error)
}