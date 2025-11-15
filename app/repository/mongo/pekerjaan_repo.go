package mongo

import (
    "context"
    "crudprojectgo/app/models"
    "crudprojectgo/app/repository"
    "time"

    "go.mongodb.org/mongo-driver/bson"
    "go.mongodb.org/mongo-driver/bson/primitive"
    "go.mongodb.org/mongo-driver/mongo"
    "go.mongodb.org/mongo-driver/mongo/options"
)

type PekerjaanMongoRepository struct {
    ColPekerjaan *mongo.Collection
    ColAlumni    *mongo.Collection
}

func NewPekerjaanMongoRepository(pCol, aCol *mongo.Collection) repository.PekerjaanRepository {
    return &PekerjaanMongoRepository{
        ColPekerjaan: pCol,
        ColAlumni:    aCol,
    }
}

func (r *PekerjaanMongoRepository) GetAll() ([]models.Pekerjaan, error) {
    ctx := context.Background()

    cur, err := r.ColPekerjaan.Find(ctx, bson.M{"is_deleted": bson.M{"$exists": false}})
    if err != nil {
        return nil, err
    }
    defer cur.Close(ctx)

    var list []models.Pekerjaan
    for cur.Next(ctx) {
        var p models.Pekerjaan
        if err := cur.Decode(&p); err != nil {
            return nil, err
        }

        var al models.Alumni
        _ = r.ColAlumni.FindOne(ctx, bson.M{"id": p.AlumniID}).Decode(&al)
        p.AlumniNama = &al.Nama
        p.UserID = &al.UserID

        list = append(list, p)
    }

    return list, nil
}

func (r *PekerjaanMongoRepository) GetByID(id int) (*models.Pekerjaan, error) {
    ctx := context.Background()

    var p models.Pekerjaan
    err := r.ColPekerjaan.FindOne(ctx, bson.M{"id": id}).Decode(&p)
    if err != nil {
        return nil, err
    }

    var al models.Alumni
    _ = r.ColAlumni.FindOne(ctx, bson.M{"id": p.AlumniID}).Decode(&al)
    p.AlumniNama = &al.Nama
    p.UserID = &al.UserID

    return &p, nil
}

func (r *PekerjaanMongoRepository) GetByAlumniID(alumniID int) ([]models.Pekerjaan, error) {
    ctx := context.Background()

    cur, err := r.ColPekerjaan.Find(ctx, bson.M{
        "alumni_id": alumniID,
        "is_deleted": bson.M{"$exists": false},
    })
    if err != nil {
        return nil, err
    }
    defer cur.Close(ctx)

    var list []models.Pekerjaan
    for cur.Next(ctx) {
        var p models.Pekerjaan
        if err := cur.Decode(&p); err != nil {
            return nil, err
        }

        var al models.Alumni
        _ = r.ColAlumni.FindOne(ctx, bson.M{"id": alumniID}).Decode(&al)
        p.AlumniNama = &al.Nama
        p.UserID = &al.UserID

        list = append(list, p)
    }

    return list, nil
}

func (r *PekerjaanMongoRepository) Create(req *models.CreatePekerjaanRequest) (*models.Pekerjaan, error) {
    ctx := context.Background()

    tMulai, _ := time.Parse("2006-01-02", req.TanggalMulaiKerja)
    var tSelesai *time.Time
    if req.TanggalSelesaiKerja != nil && *req.TanggalSelesaiKerja != "" {
        ts, _ := time.Parse("2006-01-02", *req.TanggalSelesaiKerja)
        tSelesai = &ts
    }

    now := time.Now()

    // AUTO INCREMENT SAFE
    opts := options.FindOne().SetSort(bson.M{"id": -1})
    var last models.Pekerjaan
    _ = r.ColPekerjaan.FindOne(ctx, bson.M{}, opts).Decode(&last)

    newID := last.ID + 1

    p := models.Pekerjaan{
        MongoID:             primitive.NewObjectID(),
        ID:                  newID,
        AlumniID:            req.AlumniID,
        NamaPerusahaan:      req.NamaPerusahaan,
        PosisiJabatan:       req.PosisiJabatan,
        BidangIndustri:      req.BidangIndustri,
        LokasiKerja:         req.LokasiKerja,
        GajiRange:           req.GajiRange,
        TanggalMulaiKerja:   tMulai,
        TanggalSelesaiKerja: tSelesai,
        StatusPekerjaan:     req.StatusPekerjaan,
        DeskripsiPekerjaan:  req.DeskripsiPekerjaan,
        CreatedAt:           now,
        UpdatedAt:           now,
    }

    _, err := r.ColPekerjaan.InsertOne(ctx, p)
    if err != nil {
        return nil, err
    }

    var al models.Alumni
    _ = r.ColAlumni.FindOne(ctx, bson.M{"id": req.AlumniID}).Decode(&al)
    p.AlumniNama = &al.Nama
    p.UserID = &al.UserID

    return &p, nil
}

func (r *PekerjaanMongoRepository) Update(id int, req *models.UpdatePekerjaanRequest) (*models.Pekerjaan, error) {
    ctx := context.Background()

    tMulai, _ := time.Parse("2006-01-02", req.TanggalMulaiKerja)
    var tSelesai *time.Time
    if req.TanggalSelesaiKerja != nil && *req.TanggalSelesaiKerja != "" {
        ts, _ := time.Parse("2006-01-02", *req.TanggalSelesaiKerja)
        tSelesai = &ts
    }

    update := bson.M{
        "$set": bson.M{
            "nama_perusahaan":      req.NamaPerusahaan,
            "posisi_jabatan":       req.PosisiJabatan,
            "bidang_industri":      req.BidangIndustri,
            "lokasi_kerja":         req.LokasiKerja,
            "gaji_range":           req.GajiRange,
            "tanggal_mulai_kerja":  tMulai,
            "tanggal_selesai_kerja": tSelesai,
            "status_pekerjaan":     req.StatusPekerjaan,
            "deskripsi_pekerjaan":  req.DeskripsiPekerjaan,
            "updated_at":           time.Now(),
        },
    }

    _, err := r.ColPekerjaan.UpdateOne(ctx, bson.M{"id": id}, update)
    if err != nil {
        return nil, err
    }

    return r.GetByID(id)
}

func (r *PekerjaanMongoRepository) SoftDelete(id int) error {
    ctx := context.Background()

    _, err := r.ColPekerjaan.UpdateOne(ctx,
        bson.M{"id": id},
        bson.M{"$set": bson.M{"is_deleted": time.Now()}},
    )
    return err
}

func (r *PekerjaanMongoRepository) Restore(id int) error {
    ctx := context.Background()

    _, err := r.ColPekerjaan.UpdateOne(ctx,
        bson.M{"id": id},
        bson.M{"$unset": bson.M{"is_deleted": ""}},
    )
    return err
}

func (r *PekerjaanMongoRepository) HardDelete(id int) error {
    ctx := context.Background()
    _, err := r.ColPekerjaan.DeleteOne(ctx, bson.M{"id": id})
    return err
}

func (r *PekerjaanMongoRepository) GetTrash(role string, userID int) ([]models.PekerjaanTrash, error) {
    ctx := context.Background()

    filter := bson.M{"is_deleted": bson.M{"$exists": true}}

    // kalau user biasa → hanya ambil pekerjaannya sendiri
    if role == "user" {
        // cari semua alumni milik user
        curAl, _ := r.ColAlumni.Find(ctx, bson.M{"user_id": userID})

        var alumniList []models.Alumni
        for curAl.Next(ctx) {
            var a models.Alumni
            _ = curAl.Decode(&a)
            alumniList = append(alumniList, a)
        }

        // ambil alumni_id nya
        ids := []int{}
        for _, a := range alumniList {
            ids = append(ids, a.ID)
        }

        filter["alumni_id"] = bson.M{"$in": ids}
    }

    cur, err := r.ColPekerjaan.Find(ctx, filter)
    if err != nil {
        return nil, err
    }
    defer cur.Close(ctx)

    var list []models.PekerjaanTrash
    for cur.Next(ctx) {
        var p models.PekerjaanTrash
        _ = cur.Decode(&p)
        list = append(list, p)
    }

    return list, nil
}

func (r *PekerjaanMongoRepository) CheckOwnership(pekerjaanID int, userID int) (bool, error) {
    ctx := context.Background()

    var p models.Pekerjaan
    err := r.ColPekerjaan.FindOne(ctx, bson.M{"id": pekerjaanID}).Decode(&p)
    if err != nil {
        return false, err
    }

    var al models.Alumni
    err = r.ColAlumni.FindOne(ctx, bson.M{"id": p.AlumniID}).Decode(&al)
    if err != nil {
        return false, err
    }

    return al.UserID == userID, nil
}

func (r *PekerjaanMongoRepository) CountByFilter(filter models.FilterPekerjaan) (int, error) {
    ctx := context.Background()

    q := bson.M{"is_deleted": bson.M{"$exists": false}}

    if filter.NamaPerusahaan != nil {
        q["nama_perusahaan"] = bson.M{"$regex": *filter.NamaPerusahaan, "$options": "i"}
    }
    if filter.PosisiJabatan != nil {
        q["posisi_jabatan"] = bson.M{"$regex": *filter.PosisiJabatan, "$options": "i"}
    }

    count, err := r.ColPekerjaan.CountDocuments(ctx, q)
    return int(count), err
}

func (r *PekerjaanMongoRepository) GetByFilter(filter models.FilterPekerjaan, limit, offset int, sort, order string) ([]models.Pekerjaan, error) {
    ctx := context.Background()

    q := bson.M{"is_deleted": bson.M{"$exists": false}}

    if filter.NamaPerusahaan != nil {
        q["nama_perusahaan"] = bson.M{"$regex": *filter.NamaPerusahaan, "$options": "i"}
    }
    if filter.PosisiJabatan != nil {
        q["posisi_jabatan"] = bson.M{"$regex": *filter.PosisiJabatan, "$options": "i"}
    }

    sortVal := 1
    if order == "DESC" {
        sortVal = -1
    }

    opt := options.Find().SetLimit(int64(limit)).SetSkip(int64(offset)).
        SetSort(bson.D{{Key: sort, Value: sortVal}})

    cur, err := r.ColPekerjaan.Find(ctx, q, opt)
    if err != nil {
        return nil, err
    }
    defer cur.Close(ctx)

    var list []models.Pekerjaan
    for cur.Next(ctx) {
        var p models.Pekerjaan
        _ = cur.Decode(&p)

        var al models.Alumni
        _ = r.ColAlumni.FindOne(ctx, bson.M{"id": p.AlumniID}).Decode(&al)
        p.AlumniNama = &al.Nama
        p.UserID = &al.UserID

        list = append(list, p)
    }

    return list, nil
}
