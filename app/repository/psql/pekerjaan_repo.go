package psql

import (
	"crudprojectgo/app/models"
	"crudprojectgo/app/repository"
	"database/sql"
	"time"
)

type PekerjaanSQLRepository struct {
	db *sql.DB
}

func NewPekerjaanRepository(db *sql.DB) repository.PekerjaanRepository {
	return &PekerjaanSQLRepository{db: db}
}


func (r *PekerjaanSQLRepository) GetAll() ([]models.Pekerjaan, error) {
	query := `
        SELECT 
            p.id, p.alumni_id, p.nama_perusahaan, p.posisi_jabatan,
            p.bidang_industri, p.lokasi_kerja, p.gaji_range,
            p.tanggal_mulai_kerja, p.tanggal_selesai_kerja,
            p.status_pekerjaan, p.deskripsi_pekerjaan,
            p.created_at, p.updated_at,
            a.nama AS alumni_nama, a.user_id,
            p.is_deleted
        FROM pekerjaan_alumni p
        LEFT JOIN alumni a ON p.alumni_id = a.id
        ORDER BY p.created_at DESC
    `
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Pekerjaan
	for rows.Next() {
		var p models.Pekerjaan
		if err := rows.Scan(
			&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan,
			&p.BidangIndustri, &p.LokasiKerja, &p.GajiRange,
			&p.TanggalMulaiKerja, &p.TanggalSelesaiKerja,
			&p.StatusPekerjaan, &p.DeskripsiPekerjaan,
			&p.CreatedAt, &p.UpdatedAt,
			&p.AlumniNama, &p.UserID,
			&p.IsDeleted,
		); err != nil {
			return nil, err
		}
		list = append(list, p)
	}

	return list, nil
}


func (r *PekerjaanSQLRepository) GetByID(id int) (*models.Pekerjaan, error) {
	query := `
        SELECT 
            p.id, p.alumni_id, p.nama_perusahaan, p.posisi_jabatan,
            p.bidang_industri, p.lokasi_kerja, p.gaji_range,
            p.tanggal_mulai_kerja, p.tanggal_selesai_kerja,
            p.status_pekerjaan, p.deskripsi_pekerjaan,
            p.created_at, p.updated_at,
            a.nama AS alumni_nama, a.user_id,
            p.is_deleted
        FROM pekerjaan_alumni p
        LEFT JOIN alumni a ON p.alumni_id = a.id
        WHERE p.id = $1
    `

	var p models.Pekerjaan
	err := r.db.QueryRow(query, id).Scan(
		&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan,
		&p.BidangIndustri, &p.LokasiKerja, &p.GajiRange,
		&p.TanggalMulaiKerja, &p.TanggalSelesaiKerja,
		&p.StatusPekerjaan, &p.DeskripsiPekerjaan,
		&p.CreatedAt, &p.UpdatedAt,
		&p.AlumniNama, &p.UserID,
		&p.IsDeleted,
	)

	if err != nil {
		return nil, err
	}

	return &p, nil
}


func (r *PekerjaanSQLRepository) GetByAlumniID(alumniID int) ([]models.Pekerjaan, error) {
	query := `
        SELECT 
            p.id, p.alumni_id, p.nama_perusahaan, p.posisi_jabatan,
            p.bidang_industri, p.lokasi_kerja, p.gaji_range,
            p.tanggal_mulai_kerja, p.tanggal_selesai_kerja,
            p.status_pekerjaan, p.deskripsi_pekerjaan,
            p.created_at, p.updated_at,
            a.nama AS alumni_nama, a.user_id,
            p.is_deleted
        FROM pekerjaan_alumni p
        LEFT JOIN alumni a ON p.alumni_id = a.id
        WHERE p.alumni_id = $1 AND p.is_deleted IS NULL
    `

	rows, err := r.db.Query(query, alumniID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Pekerjaan
	for rows.Next() {
		var p models.Pekerjaan
		if err := rows.Scan(
			&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan,
			&p.BidangIndustri, &p.LokasiKerja, &p.GajiRange,
			&p.TanggalMulaiKerja, &p.TanggalSelesaiKerja,
			&p.StatusPekerjaan, &p.DeskripsiPekerjaan,
			&p.CreatedAt, &p.UpdatedAt,
			&p.AlumniNama, &p.UserID,
			&p.IsDeleted,
		); err != nil {
			return nil, err
		}
		list = append(list, p)
	}

	return list, nil
}


func (r *PekerjaanSQLRepository) Create(req *models.CreatePekerjaanRequest) (*models.Pekerjaan, error) {
	tMulai, err := time.Parse("2006-01-02", req.TanggalMulaiKerja)
	if err != nil {
		return nil, err
	}

	var tSelesai *time.Time
	if req.TanggalSelesaiKerja != nil && *req.TanggalSelesaiKerja != "" {
		temp, err := time.Parse("2006-01-02", *req.TanggalSelesaiKerja)
		if err != nil {
			return nil, err
		}
		tSelesai = &temp
	}

	now := time.Now()

	query := `
        INSERT INTO pekerjaan_alumni 
        (alumni_id, nama_perusahaan, posisi_jabatan, bidang_industri, lokasi_kerja,
         gaji_range, tanggal_mulai_kerja, tanggal_selesai_kerja, status_pekerjaan,
         deskripsi_pekerjaan, created_at, updated_at)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
        RETURNING id, created_at, updated_at
    `

	var p models.Pekerjaan
	err = r.db.QueryRow(
		query,
		req.AlumniID, req.NamaPerusahaan, req.PosisiJabatan,
		req.BidangIndustri, req.LokasiKerja, req.GajiRange,
		tMulai, tSelesai, req.StatusPekerjaan,
		req.DeskripsiPekerjaan, now, now,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)

	if err != nil {
		return nil, err
	}

	// set result object
	p.AlumniID = req.AlumniID
	p.NamaPerusahaan = req.NamaPerusahaan
	p.PosisiJabatan = req.PosisiJabatan
	p.BidangIndustri = req.BidangIndustri
	p.LokasiKerja = req.LokasiKerja
	p.GajiRange = req.GajiRange
	p.TanggalMulaiKerja = tMulai
	p.TanggalSelesaiKerja = tSelesai
	p.StatusPekerjaan = req.StatusPekerjaan
	p.DeskripsiPekerjaan = req.DeskripsiPekerjaan

	return &p, nil
}


func (r *PekerjaanSQLRepository) Update(id int, req *models.UpdatePekerjaanRequest) (*models.Pekerjaan, error) {
	tMulai, err := time.Parse("2006-01-02", req.TanggalMulaiKerja)
	if err != nil {
		return nil, err
	}

	var tSelesai *time.Time
	if req.TanggalSelesaiKerja != nil && *req.TanggalSelesaiKerja != "" {
		temp, err := time.Parse("2006-01-02", *req.TanggalSelesaiKerja)
		if err != nil {
			return nil, err
		}
		tSelesai = &temp
	}

	now := time.Now()

	query := `
        UPDATE pekerjaan_alumni 
        SET nama_perusahaan=$1, posisi_jabatan=$2, bidang_industri=$3,
            lokasi_kerja=$4, gaji_range=$5, tanggal_mulai_kerja=$6,
            tanggal_selesai_kerja=$7, status_pekerjaan=$8, deskripsi_pekerjaan=$9,
            updated_at=$10
        WHERE id = $11
    `

	result, err := r.db.Exec(
		query,
		req.NamaPerusahaan, req.PosisiJabatan, req.BidangIndustri,
		req.LokasiKerja, req.GajiRange, tMulai, tSelesai,
		req.StatusPekerjaan, req.DeskripsiPekerjaan, now, id,
	)
	if err != nil {
		return nil, err
	}

	aff, _ := result.RowsAffected()
	if aff == 0 {
		return nil, sql.ErrNoRows
	}

	return r.GetByID(id)
}


func (r *PekerjaanSQLRepository) SoftDelete(id int) error {
	_, err := r.db.Exec(`
		UPDATE pekerjaan_alumni 
		SET is_deleted = NOW() 
		WHERE id = $1 AND is_deleted IS NULL
	`, id)
	return err
}

//
// =========================
// RESTORE
// =========================
func (r *PekerjaanSQLRepository) Restore(id int) error {
	_, err := r.db.Exec(`
		UPDATE pekerjaan_alumni 
		SET is_deleted = NULL, updated_at = NOW()
		WHERE id = $1
	`, id)
	return err
}


func (r *PekerjaanSQLRepository) HardDelete(id int) error {
	_, err := r.db.Exec(`DELETE FROM pekerjaan_alumni WHERE id = $1`, id)
	return err
}

func (r *PekerjaanSQLRepository) GetTrash(role string, userID int) ([]models.PekerjaanTrash, error) {
	var rows *sql.Rows
	var err error

	if role == "admin" {
		rows, err = r.db.Query(`
			SELECT p.id, p.alumni_id, p.nama_perusahaan, p.posisi_jabatan,
				   p.bidang_industri, p.lokasi_kerja, p.gaji_range,
				   p.tanggal_mulai_kerja, p.tanggal_selesai_kerja,
				   p.status_pekerjaan, p.deskripsi_pekerjaan,
				   p.created_at, p.updated_at, p.is_deleted,
				   a.nama AS alumni_nama, a.user_id
			FROM pekerjaan_alumni p
			JOIN alumni a ON a.id = p.alumni_id
			WHERE p.is_deleted IS NOT NULL
			ORDER BY p.is_deleted DESC
		`)
	} else {
		rows, err = r.db.Query(`
			SELECT p.id, p.alumni_id, p.nama_perusahaan, p.posisi_jabatan,
				   p.bidang_industri, p.lokasi_kerja, p.gaji_range,
				   p.tanggal_mulai_kerja, p.tanggal_selesai_kerja,
				   p.status_pekerjaan, p.deskripsi_pekerjaan,
				   p.created_at, p.updated_at, p.is_deleted,
				   a.nama AS alumni_nama, a.user_id
			FROM pekerjaan_alumni p
			JOIN alumni a ON a.id = p.alumni_id
			WHERE p.is_deleted IS NOT NULL AND a.user_id = $1
			ORDER BY p.is_deleted DESC
		`, userID)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.PekerjaanTrash

	for rows.Next() {
		var t models.PekerjaanTrash
		if err := rows.Scan(
			&t.ID, &t.AlumniID, &t.NamaPerusahaan, &t.PosisiJabatan,
			&t.BidangIndustri, &t.LokasiKerja, &t.GajiRange,
			&t.TanggalMulaiKerja, &t.TanggalSelesaiKerja,
			&t.StatusPekerjaan, &t.DeskripsiPekerjaan,
			&t.CreatedAt, &t.UpdatedAt, &t.IsDeleted,
			&t.AlumniNama, &t.UserID,
		); err != nil {
			return nil, err
		}
		list = append(list, t)
	}

	return list, nil
}

func (r *PekerjaanSQLRepository) CheckOwnership(pekerjaanID int, userID int) (bool, error) {
	var count int
	err := r.db.QueryRow(`
		SELECT COUNT(*) 
		FROM pekerjaan_alumni p
		JOIN alumni a ON a.id = p.alumni_id
		WHERE p.id = $1 AND a.user_id = $2
	`, pekerjaanID, userID).Scan(&count)

	return count > 0, err
}


func (r *PekerjaanSQLRepository) CountByFilter(filter models.FilterPekerjaan) (int, error) {
	var total int

	err := r.db.QueryRow(`
        SELECT COUNT(*)
        FROM pekerjaan_alumni
        WHERE 
            ($1 IS NULL OR nama_perusahaan ILIKE '%' || $1 || '%') AND
            ($2 IS NULL OR posisi_jabatan ILIKE '%' || $2 || '%') AND
            ($3 IS NULL OR bidang_industri ILIKE '%' || $3 || '%') AND
            ($4 IS NULL OR lokasi_kerja ILIKE '%' || $4 || '%') AND
            ($5 IS NULL OR status_pekerjaan ILIKE '%' || $5 || '%')
    `,
		filter.NamaPerusahaan,
		filter.PosisiJabatan,
		filter.BidangIndustri,
		filter.LokasiKerja,
		filter.StatusPekerjaan,
	).Scan(&total)

	return total, err
}


func (r *PekerjaanSQLRepository) GetByFilter(
	filter models.FilterPekerjaan,
	limit int, offset int,
	sort string, order string,
) ([]models.Pekerjaan, error) {

	if sort == "" {
		sort = "created_at"
	}
	if order != "ASC" && order != "DESC" {
		order = "DESC"
	}

	query := `
        SELECT
            p.id, p.alumni_id, p.nama_perusahaan, p.posisi_jabatan,
            p.bidang_industri, p.lokasi_kerja, p.gaji_range,
            p.tanggal_mulai_kerja, p.tanggal_selesai_kerja,
            p.status_pekerjaan, p.deskripsi_pekerjaan,
            p.created_at, p.updated_at,
            a.nama AS alumni_nama, a.user_id,
            p.is_deleted
        FROM pekerjaan_alumni p
        LEFT JOIN alumni a ON p.alumni_id = a.id
        WHERE
            ($1 IS NULL OR p.nama_perusahaan ILIKE '%' || $1 || '%') AND
            ($2 IS NULL OR p.posisi_jabatan ILIKE '%' || $2 || '%') AND
            ($3 IS NULL OR p.bidang_industri ILIKE '%' || $3 || '%') AND
            ($4 IS NULL OR p.lokasi_kerja ILIKE '%' || $4 || '%') AND
            ($5 IS NULL OR p.status_pekerjaan ILIKE '%' || $5 || '%')
        ORDER BY ` + sort + ` ` + order + `
        LIMIT $6 OFFSET $7
    `

	rows, err := r.db.Query(
		query,
		filter.NamaPerusahaan,
		filter.PosisiJabatan,
		filter.BidangIndustri,
		filter.LokasiKerja,
		filter.StatusPekerjaan,
		limit, offset,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []models.Pekerjaan
	for rows.Next() {
		var p models.Pekerjaan

		if err := rows.Scan(
			&p.ID, &p.AlumniID, &p.NamaPerusahaan, &p.PosisiJabatan,
			&p.BidangIndustri, &p.LokasiKerja, &p.GajiRange,
			&p.TanggalMulaiKerja, &p.TanggalSelesaiKerja,
			&p.StatusPekerjaan, &p.DeskripsiPekerjaan,
			&p.CreatedAt, &p.UpdatedAt,
			&p.AlumniNama, &p.UserID,
			&p.IsDeleted,
		); err != nil {
			return nil, err
		}

		list = append(list, p)
	}

	return list, nil
}
