package models

import "time"

type Purchase struct {
	PurchaseID       string    `gorm:"primaryKey;size:10" json:"purchase_id"`
	ProductID        string    `json:"product_id"`
	QuantityReceived int       `json:"quantity_received"`
	PurchaseDate     time.Time `json:"purchase_date"`
}
