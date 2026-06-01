package repository

import (
	"evermos-api/domain"

	"gorm.io/gorm"
)

type AlamatRepository struct {
	DB *gorm.DB
}

func NewAlamatRepository(db *gorm.DB) *AlamatRepository {
	return &AlamatRepository{DB: db}
}

func (r *AlamatRepository) Create(alamat *domain.Alamat) error {
	return r.DB.Create(alamat).Error
}

func (r *AlamatRepository) FindByUserID(userID uint) ([]domain.Alamat, error) {
	var alamats []domain.Alamat
	err := r.DB.Where("id_user = ?", userID).Find(&alamats).Error
	return alamats, err
}

func (r *AlamatRepository) FindByIDAndUserID(id, userID uint) (*domain.Alamat, error) {
	var alamat domain.Alamat
	err := r.DB.Where("id = ? AND id_user = ?", id, userID).First(&alamat).Error
	return &alamat, err
}

func (r *AlamatRepository) Update(alamat *domain.Alamat) error {
	return r.DB.Save(alamat).Error
}

func (r *AlamatRepository) Delete(alamat *domain.Alamat) error {
	return r.DB.Delete(alamat).Error
}
