package models

import "time"

type Sale struct {
	SaleID       string    `gorm:"primaryKey;size:10" json:"sale_id"`
	ProductID    string    `json:"product_id"`
	QuantitySold int       `json:"quantity_sold"`
	SaleDate     time.Time `json:"sale_date"`
}
