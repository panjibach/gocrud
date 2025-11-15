package models

import (
	"database/sql"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Pekerjaan struct {
	// Mongo PK
	MongoID 			primitive.ObjectID 	`bson:"_id,omitempty" json:"mongo_id,omitempty"`
	ID 					int 				`bson:"id,omitempty" json:"id"`
	AlumniID 			int 				`bson:"alumni_id" json:"alumni_id"`
	NamaPerusahaan      string     			`bson:"nama_perusahaan" json:"nama_perusahaan"`
	PosisiJabatan       string     			`bson:"posisi_jabatan" json:"posisi_jabatan"`
	BidangIndustri      string     			`bson:"bidang_industri" json:"bidang_industri"`
	LokasiKerja         string     			`bson:"lokasi_kerja" json:"lokasi_kerja"`
	GajiRange           *string    			`bson:"gaji_range,omitempty" json:"gaji_range,omitempty"`
	TanggalMulaiKerja   time.Time  			`bson:"tanggal_mulai_kerja" json:"tanggal_mulai_kerja"`
	TanggalSelesaiKerja *time.Time 			`bson:"tanggal_selesai_kerja,omitempty" json:"tanggal_selesai_kerja,omitempty"`
	StatusPekerjaan     string     			`bson:"status_pekerjaan" json:"status_pekerjaan"`
	DeskripsiPekerjaan  *string    			`bson:"deskripsi_pekerjaan,omitempty" json:"deskripsi_pekerjaan,omitempty"`
	CreatedAt 			time.Time 			`bson:"created_at" json:"created_at"`
	UpdatedAt 			time.Time 			`bson:"updated_at" json:"updated_at"`
	AlumniNama 			*string 			`bson:"alumni_nama,omitempty" json:"alumni_nama,omitempty"`
	UserID 				*int 				`bson:"user_id,omitempty" json:"user_id,omitempty"`
	IsDeleted 			sql.NullTime 		`bson:"is_deleted,omitempty" json:"is_deleted,omitempty"`
	DeletedAt 			*time.Time 			`bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}

type CreatePekerjaanRequest struct {
	AlumniID            int     `json:"alumni_id"`
	NamaPerusahaan      string  `json:"nama_perusahaan"`
	PosisiJabatan       string  `json:"posisi_jabatan"`
	BidangIndustri      string  `json:"bidang_industri"`
	LokasiKerja         string  `json:"lokasi_kerja"`
	GajiRange           *string `json:"gaji_range"`
	TanggalMulaiKerja   string  `json:"tanggal_mulai_kerja"`
	TanggalSelesaiKerja *string `json:"tanggal_selesai_kerja"`
	StatusPekerjaan     string  `json:"status_pekerjaan"`
	DeskripsiPekerjaan  *string `json:"deskripsi_pekerjaan"`
}

type UpdatePekerjaanRequest struct {
	NamaPerusahaan      string  `json:"nama_perusahaan"`
	PosisiJabatan       string  `json:"posisi_jabatan"`
	BidangIndustri      string  `json:"bidang_industri"`
	LokasiKerja         string  `json:"lokasi_kerja"`
	GajiRange           *string `json:"gaji_range"`
	TanggalMulaiKerja   string  `json:"tanggal_mulai_kerja"`
	TanggalSelesaiKerja *string `json:"tanggal_selesai_kerja"`
	StatusPekerjaan     string  `json:"status_pekerjaan"`
	DeskripsiPekerjaan  *string `json:"deskripsi_pekerjaan"`
}

type FilterPekerjaan struct {
	NamaPerusahaan    *string `json:"nama_perusahaan" query:"nama_perusahaan" bson:"nama_perusahaan,omitempty"`
	PosisiJabatan     *string `json:"posisi_jabatan" query:"posisi_jabatan" bson:"posisi_jabatan,omitempty"`
	BidangIndustri    *string `json:"bidang_industri" query:"bidang_industri" bson:"bidang_industri,omitempty"`
	LokasiKerja       *string `json:"lokasi_kerja" query:"lokasi_kerja" bson:"lokasi_kerja,omitempty"`
	GajiRange         *string `json:"gaji_range" query:"gaji_range" bson:"gaji_range,omitempty"`
	StatusPekerjaan   *string `json:"status_pekerjaan" query:"status_pekerjaan" bson:"status_pekerjaan,omitempty"`
	TahunMulaiKerja   *int    `json:"tahun_mulai" query:"tahun_mulai" bson:"tahun_mulai,omitempty"`
	TahunSelesaiKerja *int    `json:"tahun_selesai" query:"tahun_selesai" bson:"tahun_selesai,omitempty"`
}

type PekerjaanTrash struct {
	ID                  int          `json:"id"`
	AlumniID            int          `json:"alumni_id"`
	NamaPerusahaan      string       `json:"nama_perusahaan"`
	PosisiJabatan       string       `json:"posisi_jabatan"`
	BidangIndustri      string       `json:"bidang_industri"`
	LokasiKerja         string       `json:"lokasi_kerja"`
	GajiRange           *string      `json:"gaji_range"`
	TanggalMulaiKerja   time.Time    `json:"tanggal_mulai_kerja"`
	TanggalSelesaiKerja *time.Time   `json:"tanggal_selesai_kerja"`
	StatusPekerjaan     string       `json:"status_pekerjaan"`
	DeskripsiPekerjaan  *string      `json:"deskripsi_pekerjaan"`
	CreatedAt           time.Time    `json:"created_at"`
	UpdatedAt           time.Time    `json:"updated_at"`
	AlumniNama          *string      `json:"alumni_nama"`
	UserID              *int         `json:"user_id"`
	IsDeleted           sql.NullTime `json:"is_deleted"`
}
