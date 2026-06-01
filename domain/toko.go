package domain

import "time"

type Toko struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	IDUser    uint      `gorm:"not null" json:"id_user"`
	NamaToko  string    `gorm:"type:varchar(255)" json:"nama_toko"`
	URLFoto   string    `gorm:"type:varchar(255)" json:"url_foto"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
