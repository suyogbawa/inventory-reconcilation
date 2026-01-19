package config

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() error {
	dsn := "root:root@123@tcp(localhost:3306)/inventory?charset=utf8mb4&parseTime=True&loc=Local"
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println("Failed to connect to database:", err)
		return err
	}

	// Auto-migrate to ensure tables exist
	//DB.AutoMigrate(&models.Product{}, &models.WarehouseStock{}, &models.Purchase{}, &models.Sale{})
	return nil
}
