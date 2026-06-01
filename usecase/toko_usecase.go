package usecase

import (
	"errors"
	"evermos-api/domain"
	"evermos-api/repository"
)

type TokoUsecase struct {
	tokoRepo *repository.TokoRepository
}

func NewTokoUsecase(repo *repository.TokoRepository) *TokoUsecase {
	return &TokoUsecase{tokoRepo: repo}
}

type UpdateTokoRequest struct {
	NamaToko string `json:"nama_toko"`
	URLFoto  string `json:"url_foto"`
}

func (u *TokoUsecase) GetMyToko(userID uint) (*domain.Toko, error) {
	return u.tokoRepo.FindByUserID(userID)
}

func (u *TokoUsecase) UpdateMyToko(userID uint, req UpdateTokoRequest) (*domain.Toko, error) {
	toko, err := u.tokoRepo.FindByUserID(userID)
	if err != nil {
		return nil, errors.New("toko tidak ditemukan")
	}

	if req.NamaToko != "" {
		toko.NamaToko = req.NamaToko
	}
	if req.URLFoto != "" {
		toko.URLFoto = req.URLFoto
	}

	err = u.tokoRepo.UpdateToko(toko)
	if err != nil {
		return nil, errors.New("gagal mengupdate toko")
	}

	return toko, nil
}
