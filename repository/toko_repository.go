package repository

import (
	"evermos-api/domain"

	"gorm.io/gorm"
)

type TokoRepository struct {
	DB *gorm.DB
}

func NewTokoRepository(db *gorm.DB) *TokoRepository {
	return &TokoRepository{DB: db}
}

func (r *TokoRepository) FindByUserID(userID uint) (*domain.Toko, error) {
	var toko domain.Toko
	err := r.DB.Where("id_user = ?", userID).First(&toko).Error
	return &toko, err
}

func (r *TokoRepository) UpdateToko(toko *domain.Toko) error {
	return r.DB.Save(toko).Error
}
