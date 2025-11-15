package services

import (
	"crudprojectgo/app/models"
	"crudprojectgo/app/repository"
	"crudprojectgo/helper"
	"database/sql"
	"errors"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"github.com/gofiber/fiber/v2"
)

type PekerjaanService struct {
	SQLRepo    repository.PekerjaanRepository
	MongoRepo  repository.PekerjaanRepository
	AlumniRepo repository.AlumniRepository
}

func NewPekerjaanService(sql repository.PekerjaanRepository, mongo repository.PekerjaanRepository, alumni repository.AlumniRepository) *PekerjaanService {
	return &PekerjaanService{
		SQLRepo:    sql,
		MongoRepo:  mongo,
		AlumniRepo: alumni,
	}
}

func (s *PekerjaanService) repo(c *fiber.Ctx) repository.PekerjaanRepository {
	if strings.HasPrefix(c.Path(), "/api/v2") {
		return s.MongoRepo
	}
	return s.SQLRepo
}

// GetAll godoc
// @Summary Ambil semua data pekerjaan
// @Tags Pekerjaan
// @Security BearerAuth
// @Produce json
// @Success 200 {object} helper.Response{data=[]models.Pekerjaan}
// @Failure 500 {object} helper.Response
// @Router /api/v1/pekerjaan [get]
// @Router /api/v2/pekerjaan [get]
func (s *PekerjaanService) GetAll(c *fiber.Ctx) error {
	data, err := s.repo(c).GetAll()
	if err != nil {
		return helper.ErrorResponse(c, 500, "Gagal mengambil data pekerjaan")
	}
	return helper.SuccessResponse(c, "Data pekerjaan berhasil diambil", data)
}


// GetByID godoc
// @Summary Ambil detail pekerjaan berdasarkan ID
// @Tags Pekerjaan
// @Security BearerAuth
// @Produce json
// @Param id path int true "ID Pekerjaan"
// @Success 200 {object} helper.Response{data=models.Pekerjaan}
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/pekerjaan/{id} [get]
// @Router /api/v2/pekerjaan/{id} [get]
func (s *PekerjaanService) GetByID(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return helper.ErrorResponse(c, 400, "ID tidak valid")
	}

	data, err := s.repo(c).GetByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return helper.ErrorResponse(c, 404, "Data tidak ditemukan")
		}
		return helper.ErrorResponse(c, 500, "Gagal mengambil data pekerjaan")
	}

	return helper.SuccessResponse(c, "Data berhasil diambil", data)
}

///////////////////////////////////////////////////////////////
// GET BY ALUMNI
///////////////////////////////////////////////////////////////

// GetByAlumniID godoc
// @Summary Ambil pekerjaan berdasarkan alumni_id
// @Tags Pekerjaan
// @Security BearerAuth
// @Produce json
// @Param alumni_id path int true "Alumni ID"
// @Success 200 {object} helper.Response{data=[]models.Pekerjaan}
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/pekerjaan/alumni/{alumni_id} [get]
// @Router /api/v2/pekerjaan/alumni/{alumni_id} [get]
func (s *PekerjaanService) GetByAlumniID(c *fiber.Ctx) error {
	alumniID, err := c.ParamsInt("alumni_id")
	if err != nil {
		return helper.ErrorResponse(c, 400, "Alumni ID tidak valid")
	}

	_, err = s.AlumniRepo.GetByID(alumniID)
	if err != nil {
		return helper.ErrorResponse(c, 404, "Alumni tidak ditemukan")
	}

	data, err := s.repo(c).GetByAlumniID(alumniID)
	if err != nil {
		return helper.ErrorResponse(c, 500, "Gagal mengambil pekerjaan alumni")
	}

	return helper.SuccessResponse(c, "Data pekerjaan alumni berhasil diambil", data)
}

// Create godoc
// @Summary Tambah pekerjaan baru
// @Tags Pekerjaan
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param data body models.CreatePekerjaanRequest true "Payload Pekerjaan"
// @Success 201 {object} helper.Response{data=models.Pekerjaan}
// @Failure 400 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/pekerjaan [post]
// @Router /api/v2/pekerjaan [post]
func (s *PekerjaanService) Create(c *fiber.Ctx) error {
	var req models.CreatePekerjaanRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.ErrorResponse(c, 400, "Body tidak valid")
	}

	if req.AlumniID <= 0 {
		return helper.ErrorResponse(c, 400, "Alumni ID tidak valid")
	}

	_, err := s.AlumniRepo.GetByID(req.AlumniID)
	if err != nil {
		return helper.ErrorResponse(c, 404, "Alumni tidak ditemukan")
	}

	data, err := s.repo(c).Create(&req)
	if err != nil {
		return helper.ErrorResponse(c, 500, "Gagal membuat pekerjaan")
	}

	return helper.CreatedResponse(c, "Pekerjaan berhasil ditambahkan", data)
}

// Update godoc
// @Summary Update pekerjaan berdasarkan ID
// @Tags Pekerjaan
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "ID"
// @Param data body models.UpdatePekerjaanRequest true "Payload Update"
// @Success 200 {object} helper.Response{data=models.Pekerjaan}
// @Failure 400 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/pekerjaan/{id} [put]
// @Router /api/v2/pekerjaan/{id} [put]
func (s *PekerjaanService) Update(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return helper.ErrorResponse(c, 400, "ID tidak valid")
	}

	var req models.UpdatePekerjaanRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.ErrorResponse(c, 400, "Body tidak valid")
	}

	data, err := s.repo(c).Update(id, &req)
	if err != nil {
		return helper.ErrorResponse(c, 500, "Gagal mengubah pekerjaan")
	}

	return helper.SuccessResponse(c, "Pekerjaan berhasil diperbarui", data)
}

// SoftDelete godoc
// @Summary Soft delete pekerjaan
// @Tags Pekerjaan
// @Security BearerAuth
// @Param id path int true "ID"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 403 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/pekerjaan/softdel/{id} [put]
// @Router /api/v2/pekerjaan/softdel/{id} [put]
func (s *PekerjaanService) SoftDelete(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return helper.ErrorResponse(c, 400, "ID tidak valid")
	}

	role := c.Locals("role").(string)
	userID := c.Locals("user_id").(int)

	if role == "user" {
		own, _ := s.repo(c).CheckOwnership(id, userID)
		if !own {
			return helper.ErrorResponse(c, 403, "Anda tidak memiliki izin")
		}
	}

	err = s.repo(c).SoftDelete(id)
	if err != nil {
		return helper.ErrorResponse(c, 500, "Gagal soft delete")
	}

	return helper.SuccessResponse(c, "Pekerjaan berhasil disoft delete", nil)
}


// GetTrash godoc
// @Summary Ambil daftar pekerjaan yang ada di trash
// @Tags Pekerjaan
// @Security BearerAuth
// @Success 200 {object} helper.Response{data=[]models.PekerjaanTrash}
// @Failure 500 {object} helper.Response
// @Router /api/v1/pekerjaan/trash [get]
// @Router /api/v2/pekerjaan/trash [get]
func (s *PekerjaanService) GetTrash(c *fiber.Ctx) error {
	role := c.Locals("role").(string)
	userID := c.Locals("user_id").(int)

	data, err := s.repo(c).GetTrash(role, userID)
	if err != nil {
		return helper.ErrorResponse(c, 500, "Gagal mengambil trash")
	}

	return helper.SuccessResponse(c, "Data trash berhasil diambil", data)
}


// Restore godoc
// @Summary Restore pekerjaan dari trash
// @Tags Pekerjaan
// @Security BearerAuth
// @Param id path int true "ID"
// @Success 200 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/pekerjaan/restore/{id} [put]
// @Router /api/v2/pekerjaan/restore/{id} [put]
func (s *PekerjaanService) Restore(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return helper.ErrorResponse(c, 400, "ID tidak valid")
	}

	err = s.repo(c).Restore(id)
	if err != nil {
		return helper.ErrorResponse(c, 500, "Gagal restore")
	}

	return helper.SuccessResponse(c, "Data berhasil direstore", nil)
}


// HardDelete godoc
// @Summary Hard delete pekerjaan
// @Tags Pekerjaan
// @Security BearerAuth
// @Param id path int true "ID"
// @Success 200 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v1/pekerjaan/harddel/{id} [delete]
// @Router /api/v2/pekerjaan/harddel/{id} [delete]
func (s *PekerjaanService) HardDelete(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return helper.ErrorResponse(c, 400, "ID tidak valid")
	}

	data, err := s.repo(c).GetByID(id)
	if err != nil {
		return helper.ErrorResponse(c, 404, "Data tidak ditemukan")
	}

	isSoftDeleted := false

	if data.IsDeleted.Valid {          // PostgreSQL
		isSoftDeleted = true
	}
	if data.MongoID != primitive.NilObjectID && data.IsDeleted.Time != (time.Time{}) {
		isSoftDeleted = true
	}

	if !isSoftDeleted {
		return helper.ErrorResponse(c, 400, "Data belum di-soft-delete, tidak bisa hard delete")
	}

	err = s.repo(c).HardDelete(id)
	if err != nil {
		return helper.ErrorResponse(c, 500, "Gagal hard delete")
	}

	return helper.SuccessResponse(c, "Pekerjaan berhasil dihapus permanen", nil)
}


// GetByFilter godoc
// @Summary Filter data pekerjaan
// @Tags Pekerjaan
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page"
// @Param limit query int false "Limit"
// @Param sortBy query string false "Sort By"
// @Param order query string false "Order (ASC/DESC)"
// @Param nama_perusahaan query string false "Nama perusahaan"
// @Param posisi_jabatan query string false "Posisi jabatan"
// @Success 200 {object} helper.Response{data=[]models.Pekerjaan}
// @Failure 500 {object} helper.Response
// @Router /api/v1/pekerjaan/filter [get]
// @Router /api/v2/pekerjaan/filter [get]
func (s *PekerjaanService) GetByFilter(c *fiber.Ctx) error {
	page := c.QueryInt("page", 1)
	limit := c.QueryInt("limit", 10)
	offset := (page - 1) * limit
	sort := c.Query("sortBy", "created_at")
	order := strings.ToUpper(c.Query("order", "DESC"))

	f := models.FilterPekerjaan{}
	if v := c.Query("nama_perusahaan"); v != "" {
		f.NamaPerusahaan = &v
	}
	if v := c.Query("posisi_jabatan"); v != "" {
		f.PosisiJabatan = &v
	}

	data, err := s.repo(c).GetByFilter(f, limit, offset, sort, order)
	if err != nil {
		return helper.ErrorResponse(c, 500, "Gagal mengambil data filter")
	}

	total, _ := s.repo(c).CountByFilter(f)

	meta := models.MetaInfo{
		Page:  page,
		Limit: limit,
		Total: total,
		Pages: (total + limit - 1) / limit,
	}

	return helper.SuccessResponse(c, "Data filter berhasil diambil", fiber.Map{
		"meta": meta,
		"data": data,
	})
}

