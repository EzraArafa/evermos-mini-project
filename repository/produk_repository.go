package repository

import (
	"evermos-api/domain"

	"gorm.io/gorm"
)

type ProdukRepository struct {
	DB *gorm.DB
}

func NewProdukRepository(db *gorm.DB) *ProdukRepository {
	return &ProdukRepository{DB: db}
}

func (r *ProdukRepository) Create(produk *domain.Produk) error {
	return r.DB.Create(produk).Error
}

func (r *ProdukRepository) FindAll() ([]domain.Produk, error) {
	var produks []domain.Produk
	err := r.DB.Find(&produks).Error
	return produks, err
}

func (r *ProdukRepository) FindByID(id uint) (*domain.Produk, error) {
	var produk domain.Produk
	err := r.DB.First(&produk, id).Error
	return &produk, err
}

func (r *ProdukRepository) Update(produk *domain.Produk) error {
	return r.DB.Save(produk).Error
}

func (r *ProdukRepository) Delete(produk *domain.Produk) error {
	return r.DB.Delete(produk).Error
}
