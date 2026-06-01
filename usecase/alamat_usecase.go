package usecase

import (
	"errors"
	"evermos-api/domain"
	"evermos-api/repository"
)

type AlamatUsecase struct {
	alamatRepo *repository.AlamatRepository
}

func NewAlamatUsecase(repo *repository.AlamatRepository) *AlamatUsecase {
	return &AlamatUsecase{alamatRepo: repo}
}

type AlamatRequest struct {
	JudulAlamat  string `json:"judul_alamat"`
	NamaPenerima string `json:"nama_penerima"`
	NoTelp       string `json:"no_telp"`
	DetailAlamat string `json:"detail_alamat"`
}

func (u *AlamatUsecase) CreateAlamat(userID uint, req AlamatRequest) (*domain.Alamat, error) {
	alamat := domain.Alamat{
		IDUser:       userID,
		JudulAlamat:  req.JudulAlamat,
		NamaPenerima: req.NamaPenerima,
		NoTelp:       req.NoTelp,
		DetailAlamat: req.DetailAlamat,
	}

	err := u.alamatRepo.Create(&alamat)
	if err != nil {
		return nil, errors.New("gagal menyimpan alamat")
	}

	return &alamat, nil
}

func (u *AlamatUsecase) GetMyAlamat(userID uint) ([]domain.Alamat, error) {
	return u.alamatRepo.FindByUserID(userID)
}

func (u *AlamatUsecase) UpdateAlamat(id, userID uint, req AlamatRequest) (*domain.Alamat, error) {
	alamat, err := u.alamatRepo.FindByIDAndUserID(id, userID)
	if err != nil {
		return nil, errors.New("alamat tidak ditemukan")
	}

	if req.JudulAlamat != "" {
		alamat.JudulAlamat = req.JudulAlamat
	}
	if req.NamaPenerima != "" {
		alamat.NamaPenerima = req.NamaPenerima
	}
	if req.NoTelp != "" {
		alamat.NoTelp = req.NoTelp
	}
	if req.DetailAlamat != "" {
		alamat.DetailAlamat = req.DetailAlamat
	}

	err = u.alamatRepo.Update(alamat)
	if err != nil {
		return nil, errors.New("gagal mengubah alamat")
	}

	return alamat, nil
}

func (u *AlamatUsecase) DeleteAlamat(id, userID uint) error {
	alamat, err := u.alamatRepo.FindByIDAndUserID(id, userID)
	if err != nil {
		return errors.New("alamat tidak ditemukan")
	}

	return u.alamatRepo.Delete(alamat)
}
