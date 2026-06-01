package usecase

import (
	"errors"
	"evermos-api/domain"
	"evermos-api/repository"
)

type KategoriUsecase struct {
	kategoriRepo *repository.KategoriRepository
}

func NewKategoriUsecase(repo *repository.KategoriRepository) *KategoriUsecase {
	return &KategoriUsecase{kategoriRepo: repo}
}

type KategoriRequest struct {
	NamaCategory string `json:"nama_category"`
}

func (u *KategoriUsecase) CreateKategori(req KategoriRequest) (*domain.Kategori, error) {
	kategori := domain.Kategori{
		NamaCategory: req.NamaCategory,
	}

	err := u.kategoriRepo.Create(&kategori)
	if err != nil {
		return nil, errors.New("gagal menyimpan kategori")
	}

	return &kategori, nil
}

func (u *KategoriUsecase) GetAllKategori() ([]domain.Kategori, error) {
	return u.kategoriRepo.FindAll()
}

func (u *KategoriUsecase) GetKategoriByID(id uint) (*domain.Kategori, error) {
	return u.kategoriRepo.FindByID(id)
}

func (u *KategoriUsecase) UpdateKategori(id uint, req KategoriRequest) (*domain.Kategori, error) {
	kategori, err := u.kategoriRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("kategori tidak ditemukan")
	}

	if req.NamaCategory != "" {
		kategori.NamaCategory = req.NamaCategory
	}

	err = u.kategoriRepo.Update(kategori)
	if err != nil {
		return nil, errors.New("gagal mengubah kategori")
	}

	return kategori, nil
}

func (u *KategoriUsecase) DeleteKategori(id uint) error {
	kategori, err := u.kategoriRepo.FindByID(id)
	if err != nil {
		return errors.New("kategori tidak ditemukan")
	}

	return u.kategoriRepo.Delete(kategori)
}
