package models

type Product struct {
	ProductID    string `gorm:"primaryKey;size:10;column:product_id" json:"product_id"`
	Name         string `json:"name"`
	Category     string `json:"category"`
	ReorderLevel int    `json:"reorder_level"`
}
