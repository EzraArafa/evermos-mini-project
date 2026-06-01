package domain

import "time"

type LogProduk struct {
	ID            uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	IDProduk      uint      `json:"id_produk"`
	NamaProduk    string    `gorm:"type:varchar(255)" json:"nama_produk"`
	Slug          string    `gorm:"type:varchar(255)" json:"slug"`
	HargaReseller int       `json:"harga_reseller"`
	HargaKonsumen int       `json:"harga_konsumen"`
	Deskripsi     string    `gorm:"type:text" json:"deskripsi"`
	IDToko        uint      `json:"id_toko"`
	IDCategory    uint      `json:"id_category"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
