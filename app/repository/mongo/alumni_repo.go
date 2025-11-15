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

type AlumniMongoRepository struct {
	col *mongo.Collection
}

func NewAlumniMongoRepository(col *mongo.Collection) repository.AlumniRepository {
	return &AlumniMongoRepository{
		col: col, 
	}
}



func (r *AlumniMongoRepository) GetAll() ([]models.Alumni, error) {
	ctx := context.Background()

	cur, err := r.col.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var list []models.Alumni

	for cur.Next(ctx) {
		var a models.Alumni
		if err := cur.Decode(&a); err != nil {
			return nil, err
		}
		list = append(list, a)
	}

	return list, nil
}

func (r *AlumniMongoRepository) GetByID(id int) (*models.Alumni, error) {
	ctx := context.Background()

	var a models.Alumni
	err := r.col.FindOne(ctx, bson.M{"id": id}).Decode(&a)
	if err != nil {
		return nil, err
	}
	return &a, nil
}


func (r *AlumniMongoRepository) Create(req *models.CreateAlumni) (*models.Alumni, error) {
	ctx := context.Background()

	now := time.Now()

	id := primitive.NewObjectID()

	a := models.Alumni{
		MongoID:     &id,
		NIM:         req.NIM,
		Nama:        req.Nama,
		Jurusan:     req.Jurusan,
		Angkatan:    req.Angkatan,
		TahunLulus:  req.TahunLulus,
		Email:       req.Email,
		NoTelepon:   req.NoTelepon,
		Alamat:      req.Alamat,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	_, err := r.col.InsertOne(ctx, a)
	if err != nil {
		return nil, err
	}

	return &a, nil
}

func (r *AlumniMongoRepository) Update(id int, req *models.UpdateAlumni) (*models.Alumni, error) {
	ctx := context.Background()

	update := bson.M{
		"$set": bson.M{
			"nama":         req.Nama,
			"jurusan":      req.Jurusan,
			"angkatan":     req.Angkatan,
			"tahun_lulus":  req.TahunLulus,
			"email":        req.Email,
			"no_telepon":   req.NoTelepon,
			"alamat":       req.Alamat,
			"updated_at":   time.Now(),
		},
	}

	_, err := r.col.UpdateOne(ctx, bson.M{"id": id}, update)
	if err != nil {
		return nil, err
	}

	return r.GetByID(id)
}

func (r *AlumniMongoRepository) Delete(id int) error {
	ctx := context.Background()
	_, err := r.col.DeleteOne(ctx, bson.M{"id": id})
	return err
}


func (r *AlumniMongoRepository) GetByFilter(search, sortBy, order string, limit, offset int) ([]models.FilterAlumni, error) {
	ctx := context.Background()

	// FILTER SEDERHANA: hanya nama ILIKE search
	filter := bson.M{
		"nama": bson.M{"$regex": search, "$options": "i"},
	}

	opt := options.Find().
		SetLimit(int64(limit)).
		SetSkip(int64(offset))

	cur, err := r.col.Find(ctx, filter, opt)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	var list []models.FilterAlumni
	for cur.Next(ctx) {
		var a models.Alumni
		if err := cur.Decode(&a); err != nil {
			return nil, err
		}

		list = append(list, models.FilterAlumni{
			Nama:           a.Nama,
			Jurusan:        a.Jurusan,
			Angkatan:       a.Angkatan,
			TahunLulus:     a.TahunLulus,
			NamaPerusahaan: nil,   // Mongo tidak punya join pekerjaan
			StatusPekerjaan:nil,
		})
	}

	return list, nil
}

func (r *AlumniMongoRepository) CountAlumniRepo(search string) (int, error) {
	ctx := context.Background()

	filter := bson.M{
		"nama": bson.M{"$regex": search, "$options": "i"},
	}

	count, err := r.col.CountDocuments(ctx, filter)
	return int(count), err
}
