package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)


type Alumni struct {
	MongoID     *primitive.ObjectID 	`json:"mongo_id,omitempty" bson:"_id,omitempty"`
	ID          int        				`json:"id" bson:"id,omitempty"`
    NIM         string     				`json:"nim" bson:"nim"`
    Nama        string     				`json:"nama" bson:"nama"`
    Jurusan     string     				`json:"jurusan" bson:"jurusan"`
    Angkatan    int        				`json:"angkatan" bson:"angkatan"`
    TahunLulus  int        				`json:"tahun_lulus" bson:"tahun_lulus"`
    Email       string     				`json:"email" bson:"email"`
    NoTelepon   *string    				`json:"no_telepon" bson:"no_telepon,omitempty"`
    Alamat      *string    				`json:"alamat" bson:"alamat,omitempty"`
    CreatedAt   time.Time  				`json:"created_at" bson:"created_at"`
    UpdatedAt   time.Time  				`json:"updated_at" bson:"updated_at"`
    UserID      int        				`json:"user_id" bson:"user_id"`
}


type CreateAlumni struct {
    NIM         string  `json:"nim" bson:"nim"`
    Nama        string  `json:"nama" bson:"nama"`
    Jurusan     string  `json:"jurusan" bson:"jurusan"`
    Angkatan    int     `json:"angkatan" bson:"angkatan"`
    TahunLulus  int     `json:"tahun_lulus" bson:"tahun_lulus"`
    Email       string  `json:"email" bson:"email"`
    NoTelepon   *string `json:"no_telepon" bson:"no_telepon,omitempty"`
    Alamat      *string `json:"alamat" bson:"alamat,omitempty"`
}


type UpdateAlumni struct {
    Nama        string  `json:"nama" bson:"nama"`
    Jurusan     string  `json:"jurusan" bson:"jurusan"`
    Angkatan    int     `json:"angkatan" bson:"angkatan"`
    TahunLulus  int     `json:"tahun_lulus" bson:"tahun_lulus"`
    Email       string  `json:"email" bson:"email"`
    NoTelepon   *string `json:"no_telepon" bson:"no_telepon,omitempty"`
    Alamat      *string `json:"alamat" bson:"alamat,omitempty"`
}

type FilterAlumni struct {
    Nama            string  `json:"nama" query:"nama" bson:"nama,omitempty"`
    Jurusan         string  `json:"jurusan" query:"jurusan" bson:"jurusan,omitempty"`
    Angkatan        int     `json:"angkatan" query:"angkatan" bson:"angkatan,omitempty"`
    TahunLulus      int     `json:"tahun_lulus" query:"tahun_lulus" bson:"tahun_lulus,omitempty"`
    NamaPerusahaan  *string `json:"nama_perusahaan" query:"nama_perusahaan" bson:"nama_perusahaan,omitempty"`
    StatusPekerjaan *string `json:"status_pekerjaan" query:"status_pekerjaan" bson:"status_pekerjaan,omitempty"`
}