package repository

import (
	"evermos-api/domain"

	"gorm.io/gorm"
)

type FotoProdukRepository struct {
	DB *gorm.DB
}

func NewFotoProdukRepository(db *gorm.DB) *FotoProdukRepository {
	return &FotoProdukRepository{DB: db}
}

func (r *FotoProdukRepository) Create(foto *domain.FotoProduk) error {
	return r.DB.Create(foto).Error
}
