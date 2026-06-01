package usecase

import (
	"errors"
	"evermos-api/domain"
	"evermos-api/repository"
	"fmt"
	"strings"
	"time"
)

type ProdukUsecase struct {
	produkRepo *repository.ProdukRepository
	tokoRepo   *repository.TokoRepository
}

func NewProdukUsecase(produkRepo *repository.ProdukRepository, tokoRepo *repository.TokoRepository) *ProdukUsecase {
	return &ProdukUsecase{
		produkRepo: produkRepo,
		tokoRepo:   tokoRepo,
	}
}

type ProdukRequest struct {
	NamaProduk    string `json:"nama_produk"`
	HargaReseller int    `json:"harga_reseller"`
	HargaKonsumen int    `json:"harga_konsumen"`
	Stok          int    `json:"stok"`
	Deskripsi     string `json:"deskripsi"`
	IDCategory    uint   `json:"id_category"`
}

func (u *ProdukUsecase) CreateProduk(userID uint, req ProdukRequest) (*domain.Produk, error) {
	toko, err := u.tokoRepo.FindByUserID(userID)
	if err != nil {
		return nil, errors.New("toko tidak ditemukan")
	}

	slug := strings.ToLower(strings.ReplaceAll(req.NamaProduk, " ", "-")) + "-" + fmt.Sprintf("%d", time.Now().Unix())

	produk := domain.Produk{
		NamaProduk:    req.NamaProduk,
		Slug:          slug,
		HargaReseller: req.HargaReseller,
		HargaKonsumen: req.HargaKonsumen,
		Stok:          req.Stok,
		Deskripsi:     req.Deskripsi,
		IDToko:        toko.ID,
		IDCategory:    req.IDCategory,
	}

	err = u.produkRepo.Create(&produk)
	if err != nil {
		return nil, errors.New("gagal menyimpan produk")
	}

	return &produk, nil
}

func (u *ProdukUsecase) GetAllProduk() ([]domain.Produk, error) {
	return u.produkRepo.FindAll()
}

func (u *ProdukUsecase) GetProdukByID(id uint) (*domain.Produk, error) {
	return u.produkRepo.FindByID(id)
}

func (u *ProdukUsecase) UpdateProduk(id, userID uint, req ProdukRequest) (*domain.Produk, error) {
	toko, err := u.tokoRepo.FindByUserID(userID)
	if err != nil {
		return nil, errors.New("toko tidak ditemukan")
	}

	produk, err := u.produkRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("produk tidak ditemukan")
	}

	if produk.IDToko != toko.ID {
		return nil, errors.New("anda tidak memiliki akses")
	}

	if req.NamaProduk != "" {
		produk.NamaProduk = req.NamaProduk
		produk.Slug = strings.ToLower(strings.ReplaceAll(req.NamaProduk, " ", "-")) + "-" + fmt.Sprintf("%d", time.Now().Unix())
	}
	if req.HargaReseller != 0 {
		produk.HargaReseller = req.HargaReseller
	}
	if req.HargaKonsumen != 0 {
		produk.HargaKonsumen = req.HargaKonsumen
	}
	if req.Stok != 0 {
		produk.Stok = req.Stok
	}
	if req.Deskripsi != "" {
		produk.Deskripsi = req.Deskripsi
	}
	if req.IDCategory != 0 {
		produk.IDCategory = req.IDCategory
	}

	err = u.produkRepo.Update(produk)
	if err != nil {
		return nil, errors.New("gagal mengubah produk")
	}

	return produk, nil
}

func (u *ProdukUsecase) DeleteProduk(id, userID uint) error {
	toko, err := u.tokoRepo.FindByUserID(userID)
	if err != nil {
		return errors.New("toko tidak ditemukan")
	}

	produk, err := u.produkRepo.FindByID(id)
	if err != nil {
		return errors.New("produk tidak ditemukan")
	}

	if produk.IDToko != toko.ID {
		return errors.New("anda tidak memiliki akses")
	}

	return u.produkRepo.Delete(produk)
}
