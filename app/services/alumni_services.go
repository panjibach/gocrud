package services

import (
	"crudprojectgo/app/models"
	"crudprojectgo/app/repository"
	"crudprojectgo/helper"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type AlumniService struct {
	repo repository.AlumniRepository
}

func NewAlumniService(repo repository.AlumniRepository) *AlumniService {
	return &AlumniService{repo: repo}
}


func (s *AlumniService) GetAll(c *fiber.Ctx) error {
    data, err := s.repo.GetAll()
    if err != nil {
        return helper.ErrorResponse(c, 500, "gagal mengambil data alumni")
    }
    return helper.SuccessResponse(c, "data alumni berhasil diambil", data)
}

// GetAllAlumniByFilter - GET /alumni-management/alumni
func (s *AlumniService) GetAllByFilter(c *fiber.Ctx) error {

    // Pagination
    page, _ := strconv.Atoi(c.Query("page", "1"))
    limit, _ := strconv.Atoi(c.Query("limit", "10"))
    offset := (page - 1) * limit

    // Sorting
    sortBy := c.Query("sortBy", "created_at")
    order := strings.ToLower(c.Query("order", "desc"))

    if order != "asc" && order != "desc" {
        order = "desc"
    }

    // Search
    search := c.Query("search", "")

    // Panggil repository
    data, err := s.repo.GetByFilter(search, sortBy, order, limit, offset)
    if err != nil {
        return helper.ErrorResponse(c, 500, "gagal mengambil data alumni")
    }

    total, err := s.repo.CountAlumniRepo(search)
    if err != nil {
        return helper.ErrorResponse(c, 500, "gagal menghitung total data alumni")
    }

    // Response
    response := models.AlumniResponse{
        Data: data,
        Meta: models.MetaInfo{
            Page:   page,
            Limit:  limit,
            Total:  total,
            Pages:  (total + limit - 1) / limit,
            SortBy: sortBy,
            Order:  order,
            Search: search,
        },
    }

    return helper.SuccessResponse(c, "Data alumni berhasil diambil", response)
}

// GetAlumniByID - GET /alumni-management/alumni/:id
func (s *AlumniService) GetByID(c *fiber.Ctx) error {
    id, err := strconv.Atoi(c.Params("id"))
    if err != nil {
        return helper.ErrorResponse(c, 400, "ID tidak valid")
    }

    data, err := s.repo.GetByID(id)
    if err != nil {
        return helper.ErrorResponse(c, 404, "alumni tidak ditemukan")
    }

    return helper.SuccessResponse(c, "Data alumni berhasil diambil", data)
}


// CreateAlumni - POST /alumni-management/alumni
func (s *AlumniService) Create(c *fiber.Ctx) error {
    var req models.CreateAlumni

    if err := c.BodyParser(&req); err != nil {
        return helper.ErrorResponse(c, 400, "request body tidak valid")
    }

    if strings.TrimSpace(req.NIM) == "" ||
        strings.TrimSpace(req.Nama) == "" ||
        strings.TrimSpace(req.Jurusan) == "" ||
        strings.TrimSpace(req.Email) == "" {
        return helper.ErrorResponse(c, 400, "semua field wajib diisi")
    }

    if req.Angkatan <= 0 || req.TahunLulus <= 0 {
        return helper.ErrorResponse(c, 400, "angkatan dan tahun lulus harus valid")
    }

    data, err := s.repo.Create(&req)
    if err != nil {
        return helper.ErrorResponse(c, 500, "gagal menambahkan alumni")
    }

    return helper.CreatedResponse(c, "alumni berhasil ditambahkan", data)
}

// UpdateAlumni - PUT /alumni-management/alumni/:id
func (s *AlumniService) Update(c *fiber.Ctx) error {
    id, err := strconv.Atoi(c.Params("id"))
    if err != nil {
        return helper.ErrorResponse(c, 400, "ID tidak valid")
    }

    var req models.UpdateAlumni
    if err := c.BodyParser(&req); err != nil {
        return helper.ErrorResponse(c, 400, "request body tidak valid")
    }

    if strings.TrimSpace(req.Nama) == "" ||
        strings.TrimSpace(req.Jurusan) == "" ||
        strings.TrimSpace(req.Email) == "" {
        return helper.ErrorResponse(c, 400, "semua field wajib diisi")
    }

    data, err := s.repo.Update(id, &req)
    if err != nil {
        return helper.ErrorResponse(c, 500, "gagal mengupdate alumni")
    }

    return helper.SuccessResponse(c, "alumni berhasil diupdate", data)
}


// DeleteAlumni - DELETE /alumni-management/alumni/:id
func (s *AlumniService) Delete(c *fiber.Ctx) error {
    id, err := strconv.Atoi(c.Params("id"))
    if err != nil {
        return helper.ErrorResponse(c, 400, "ID tidak valid")
    }

    err = s.repo.Delete(id)
    if err != nil {
        return helper.ErrorResponse(c, 500, "gagal menghapus alumni")
    }

    return helper.SuccessResponse(c, "alumni berhasil dihapus", nil)
}