package repository

import (
	"evermos-api/domain"

	"gorm.io/gorm"
)

type KategoriRepository struct {
	DB *gorm.DB
}

func NewKategoriRepository(db *gorm.DB) *KategoriRepository {
	return &KategoriRepository{DB: db}
}

func (r *KategoriRepository) Create(kategori *domain.Kategori) error {
	return r.DB.Create(kategori).Error
}

func (r *KategoriRepository) FindAll() ([]domain.Kategori, error) {
	var kategoris []domain.Kategori
	err := r.DB.Find(&kategoris).Error
	return kategoris, err
}

func (r *KategoriRepository) FindByID(id uint) (*domain.Kategori, error) {
	var kategori domain.Kategori
	err := r.DB.First(&kategori, id).Error
	return &kategori, err
}

func (r *KategoriRepository) Update(kategori *domain.Kategori) error {
	return r.DB.Save(kategori).Error
}

func (r *KategoriRepository) Delete(kategori *domain.Kategori) error {
	return r.DB.Delete(kategori).Error
}
