package usecase

import (
	"errors"
	"evermos-api/domain"
	"evermos-api/repository"
	"fmt"
	"time"
)

type TrxUsecase struct {
	trxRepo    *repository.TrxRepository
	produkRepo *repository.ProdukRepository
}

func NewTrxUsecase(trxRepo *repository.TrxRepository, produkRepo *repository.ProdukRepository) *TrxUsecase {
	return &TrxUsecase{
		trxRepo:    trxRepo,
		produkRepo: produkRepo,
	}
}

type DetailCheckoutRequest struct {
	IDProduk  uint `json:"id_produk"`
	Kuantitas int  `json:"kuantitas"`
}

type CheckoutRequest struct {
	AlamatPengiriman uint                    `json:"alamat_pengiriman"`
	MethodBayar      string                  `json:"method_bayar"`
	Detail           []DetailCheckoutRequest `json:"detail"`
}

func (u *TrxUsecase) Checkout(userID uint, req CheckoutRequest) error {
	if len(req.Detail) == 0 {
		return errors.New("keranjang belanja kosong")
	}

	// Generate Kode Invoice unik (contoh: INV-1-1718294...)
	kodeInvoice := fmt.Sprintf("INV-%d-%d", userID, time.Now().Unix())

	trx := &domain.Trx{
		IDUser:           userID,
		AlamatPengiriman: req.AlamatPengiriman,
		MethodBayar:      req.MethodBayar,
		KodeInvoice:      kodeInvoice,
		HargaTotal:       0,
	}

	var items []repository.TrxItemData

	for _, d := range req.Detail {
		produk, err := u.produkRepo.FindByID(d.IDProduk)
		if err != nil {
			return errors.New("produk tidak ditemukan")
		}

		if produk.Stok < d.Kuantitas {
			return errors.New("stok produk " + produk.NamaProduk + " tidak mencukupi")
		}

		// Kurangi stok secara logikal di memori
		produk.Stok -= d.Kuantitas

		// Hitung subtotal harga
		hargaTotalItem := produk.HargaKonsumen * d.Kuantitas
		trx.HargaTotal += hargaTotalItem

		// Siapkan Log Produk
		logProduk := &domain.LogProduk{
			IDProduk:      produk.ID,
			NamaProduk:    produk.NamaProduk,
			Slug:          produk.Slug,
			HargaReseller: produk.HargaReseller,
			HargaKonsumen: produk.HargaKonsumen,
			Deskripsi:     produk.Deskripsi,
			IDToko:        produk.IDToko,
			IDCategory:    produk.IDCategory,
		}

		// Siapkan Detail Transaksi
		detailTrx := &domain.DetailTrx{
			IDToko:     produk.IDToko,
			Kuantitas:  d.Kuantitas,
			HargaTotal: hargaTotalItem,
		}

		items = append(items, repository.TrxItemData{
			Produk:    produk,
			LogProduk: logProduk,
			DetailTrx: detailTrx,
		})
	}

	data := repository.TrxData{
		Trx:   trx,
		Items: items,
	}

	return u.trxRepo.CreateTransaction(data)
}
