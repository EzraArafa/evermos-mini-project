package repository

import (
	"evermos-api/domain"

	"gorm.io/gorm"
)

type TrxRepository struct {
	DB *gorm.DB
}

func NewTrxRepository(db *gorm.DB) *TrxRepository {
	return &TrxRepository{DB: db}
}

// TrxData adalah struktur bantuan untuk membawa banyak data sekaligus ke dalam transaksi
type TrxData struct {
	Trx   *domain.Trx
	Items []TrxItemData
}

type TrxItemData struct {
	Produk    *domain.Produk
	LogProduk *domain.LogProduk
	DetailTrx *domain.DetailTrx
}

func (r *TrxRepository) CreateTransaction(data TrxData) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		// 1. Simpan data transaksi utama (Trx)
		if err := tx.Create(data.Trx).Error; err != nil {
			return err
		}

		// 2. Proses setiap barang yang dibeli
		for _, item := range data.Items {
			// a. Update stok produk yang berkurang
			if err := tx.Save(item.Produk).Error; err != nil {
				return err
			}

			// b. Simpan snapshot produk ke tabel LogProduk
			if err := tx.Create(item.LogProduk).Error; err != nil {
				return err
			}

			// c. Masukkan ID transaksi dan ID log yang baru terbuat ke DetailTrx
			item.DetailTrx.IDTrx = data.Trx.ID
			item.DetailTrx.IDLogProduk = item.LogProduk.ID

			// d. Simpan DetailTrx
			if err := tx.Create(item.DetailTrx).Error; err != nil {
				return err
			}
		}

		return nil
	})
}
