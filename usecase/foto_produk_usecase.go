package usecase

import (
	"errors"
	"evermos-api/domain"
	"evermos-api/repository"
)

type FotoProdukUsecase struct {
	fotoRepo   *repository.FotoProdukRepository
	produkRepo *repository.ProdukRepository
	tokoRepo   *repository.TokoRepository
}

func NewFotoProdukUsecase(fotoRepo *repository.FotoProdukRepository, produkRepo *repository.ProdukRepository, tokoRepo *repository.TokoRepository) *FotoProdukUsecase {
	return &FotoProdukUsecase{
		fotoRepo:   fotoRepo,
		produkRepo: produkRepo,
		tokoRepo:   tokoRepo,
	}
}

func (u *FotoProdukUsecase) CreateFoto(userID uint, produkID uint, url string) (*domain.FotoProduk, error) {
	toko, err := u.tokoRepo.FindByUserID(userID)
	if err != nil {
		return nil, errors.New("toko tidak ditemukan")
	}

	produk, err := u.produkRepo.FindByID(produkID)
	if err != nil {
		return nil, errors.New("produk tidak ditemukan")
	}

	if produk.IDToko != toko.ID {
		return nil, errors.New("anda tidak memiliki akses ke produk ini")
	}

	foto := domain.FotoProduk{
		IDProduk: produkID,
		URL:      url,
	}

	err = u.fotoRepo.Create(&foto)
	if err != nil {
		return nil, errors.New("gagal menyimpan data foto")
	}

	return &foto, nil
}
