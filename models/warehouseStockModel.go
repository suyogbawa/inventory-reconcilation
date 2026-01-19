package models

type WarehouseStock struct {
	WarehouseID    string  `gorm:"primaryKey;size:10" json:"warehouse_id"`
	ProductID      string  `gorm:"primaryKey;size:10" json:"product_id"`
	QuantityOnHand int     `json:"quantity_on_hand"`
	Product        Product `gorm:"foreignKey:ProductID"`
}
