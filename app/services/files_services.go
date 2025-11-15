package services

import (
	"crudprojectgo/app/models"
	"crudprojectgo/app/repository"
	"crudprojectgo/helper"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
)


type FileServiceMongo struct {
	Repo repository.FileRepository
}

func NewFileServiceMongo(r repository.FileRepository) *FileServiceMongo {
	return &FileServiceMongo{Repo: r}
}

// UploadFoto godoc
// @Summary Upload foto user
// @Description Unggah file foto (jpg/jpeg/png, max 1MB). Hanya admin atau user yang sama yang bisa upload.
// @Tags File Uploads
// @Security BearerAuth
// @Accept multipart/form-data
// @Produce json
// @Param user_id path string true "User ID"
// @Param foto formData file true "Foto File"
// @Success 201 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 403 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v2/files/foto/{user_id} [post]
func (s *FileServiceMongo) UploadFoto(c *fiber.Ctx) error {
	userID := fmt.Sprintf("%v", c.Locals("user_id"))
	role := fmt.Sprintf("%v", c.Locals("role"))
	paramUserID := c.Params("user_id")

	if role != "admin" && userID != paramUserID {
		return helper.ErrorResponse(c, fiber.StatusForbidden, "Anda hanya dapat mengunggah foto untuk akun Anda sendiri")
	}

	file, err := c.FormFile("foto")
	if err != nil {
		return helper.ErrorResponse(c, 400, "File foto tidak ditemukan")
	}

	if file.Size > 1*1024*1024 {
		return helper.ErrorResponse(c, 400, "Ukuran file maksimal 1MB")
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" {
		return helper.ErrorResponse(c, 400, "Format foto harus jpg, jpeg, atau png")
	}

	saveDir := fmt.Sprintf("./uploads/foto/%s", paramUserID)
	if err := os.MkdirAll(saveDir, os.ModePerm); err != nil {
		return helper.ErrorResponse(c, 500, "Gagal membuat direktori penyimpanan")
	}

	savePath := filepath.Join(saveDir, file.Filename)
	if err := c.SaveFile(file, savePath); err != nil {
		return helper.ErrorResponse(c, 500, "Gagal menyimpan file")
	}

	record := models.File{
		ID:           primitive.NewObjectID(),
		FileName:     file.Filename,
		OriginalName: file.Filename,
		FilePath:     savePath,
		FileSize:     file.Size,
		FileType:     "foto",
		UploadedAt:   time.Now(),
		UpdatedAt:    time.Now(),
		Version:      1,
	}

	if err := s.Repo.Create(&record); err != nil {
		return helper.ErrorResponse(c, 500, fmt.Sprintf("Gagal menyimpan metadata: %v", err))
	}

	return helper.CreatedResponse(c, "Foto berhasil diunggah", record)
}

// UploadSertifikat godoc
// @Summary Upload sertifikat user
// @Description Unggah file sertifikat (PDF max 2MB). Hanya admin atau user yang sama yang bisa upload.
// @Tags File Uploads
// @Security BearerAuth
// @Accept multipart/form-data
// @Produce json
// @Param user_id path string true "User ID"
// @Param sertifikat formData file true "PDF File"
// @Success 201 {object} helper.Response
// @Failure 400 {object} helper.Response
// @Failure 403 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v2/files/sertifikat/{user_id} [post]
func (s *FileServiceMongo) UploadSertifikat(c *fiber.Ctx) error {
	userID := fmt.Sprintf("%v", c.Locals("user_id"))
	role := fmt.Sprintf("%v", c.Locals("role"))
	paramUserID := c.Params("user_id")

	if role != "admin" && userID != paramUserID {
		return helper.ErrorResponse(c, fiber.StatusForbidden, "Anda hanya dapat mengunggah sertifikat untuk akun Anda sendiri")
	}

	file, err := c.FormFile("sertifikat")
	if err != nil {
		return helper.ErrorResponse(c, 400, "File sertifikat tidak ditemukan")
	}

	if file.Size > 2*1024*1024 {
		return helper.ErrorResponse(c, 400, "Ukuran file maksimal 2MB")
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".pdf" {
		return helper.ErrorResponse(c, 400, "Format file harus PDF")
	}

	saveDir := fmt.Sprintf("./uploads/sertifikat/%s", paramUserID)
	if err := os.MkdirAll(saveDir, os.ModePerm); err != nil {
		return helper.ErrorResponse(c, 500, "Gagal membuat direktori penyimpanan")
	}

	savePath := filepath.Join(saveDir, file.Filename)
	if err := c.SaveFile(file, savePath); err != nil {
		return helper.ErrorResponse(c, 500, "Gagal menyimpan file")
	}

	record := models.File{
		ID:           primitive.NewObjectID(),
		FileName:     file.Filename,
		OriginalName: file.Filename,
		FilePath:     savePath,
		FileSize:     file.Size,
		FileType:     "sertifikat",
		UploadedAt:   time.Now(),
		UpdatedAt:    time.Now(),
		Version:      1,
	}

	if err := s.Repo.Create(&record); err != nil {
		return helper.ErrorResponse(c, 500, fmt.Sprintf("Gagal menyimpan metadata: %v", err))
	}

	return helper.CreatedResponse(c, "Sertifikat berhasil diunggah", record)
}

// GetAllFiles godoc
// @Summary Ambil semua metadata file
// @Description Mengambil semua metadata file dari MongoDB
// @Tags File Uploads
// @Security BearerAuth
// @Produce json
// @Success 200 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v2/files [get]
func (s *FileServiceMongo) GetAllFiles(c *fiber.Ctx) error {
	files, err := s.Repo.FindAll()
	if err != nil {
		return helper.ErrorResponse(c, 500, err.Error())
	}

	return helper.SuccessResponse(c, "Berhasil mengambil semua file", files)
}

// GetFileByID godoc
// @Summary Ambil metadata file berdasarkan ID
// @Description Mengambil satu metadata file
// @Tags File Uploads
// @Security BearerAuth
// @Produce json
// @Param id path string true "File ID"
// @Success 200 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Router /api/v2/files/{id} [get]
func (s *FileServiceMongo) GetFileByID(c *fiber.Ctx) error {
	id := c.Params("id")
	file, err := s.Repo.FindByID(id)
	if err != nil {
		return helper.ErrorResponse(c, 404, err.Error())
	}

	return helper.SuccessResponse(c, "Berhasil mengambil file", file)
}

// DeleteFile godoc
// @Summary Hapus file berdasarkan ID
// @Description Menghapus file fisik + metadata di database (Admin only)
// @Tags File Uploads
// @Security BearerAuth
// @Param id path string true "File ID"
// @Success 200 {object} helper.Response
// @Failure 403 {object} helper.Response
// @Failure 404 {object} helper.Response
// @Failure 500 {object} helper.Response
// @Router /api/v2/files/{id} [delete]
func (s *FileServiceMongo) DeleteFile(c *fiber.Ctx) error {
	role := fmt.Sprintf("%v", c.Locals("role"))
	if role != "admin" {
		return helper.ErrorResponse(c, fiber.StatusForbidden, "Hanya admin yang dapat menghapus file")
	}

	id := c.Params("id")
	file, err := s.Repo.FindByID(id)
	if err != nil {
		return helper.ErrorResponse(c, 404, err.Error())
	}

	if err := os.Remove(file.FilePath); err != nil {
		return helper.ErrorResponse(c, 500, "Gagal menghapus file dari sistem")
	}

	if err := s.Repo.Delete(id); err != nil {
		return helper.ErrorResponse(c, 500, "Gagal menghapus metadata dari database")
	}

	return helper.SuccessResponse(c, "File berhasil dihapus", nil)
}
