package model

type Product struct {
	ID    uint   `gorm:"primarykey" json:"id"`
	Name  string `gorm:"size:255;not null" json:"name"`
	Price int    `gorm:"not null" json:"price"`
}
