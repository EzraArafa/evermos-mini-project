package domain

import "time"

type Kategori struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	NamaCategory string    `gorm:"type:varchar(255)" json:"nama_category"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
