package services

import (
	"encoding/csv"
	"fmt"
	"inventory-reconsilation/config"
	"inventory-reconsilation/models"
	"os"
	"strconv"
	"time"

	"gorm.io/gorm"
)

func InitCSVToDBImport() error {
	// err := LoadProductsCSV(config.DB, "/Users/suyogbawa/Suyog/inventory_dummy_csv/products.csv")
	// if err != nil {
	// 	fmt.Println(err)
	// 	return err
	// }
	err := LoadPurchasesCSV(config.DB, "/Users/suyogbawa/Suyog/inventory_dummy_csv/purchases.csv")
	if err != nil {
		fmt.Println(err)
		return err
	}

	err = LoadSalesCSV(config.DB, "/Users/suyogbawa/Suyog/inventory_dummy_csv/sales.csv")
	if err != nil {
		fmt.Println(err)
		return err
	}

	err = LoadWarehouseStockCSV(config.DB, "/Users/suyogbawa/Suyog/inventory_dummy_csv/warehouse_stock.csv")
	if err != nil {
		fmt.Println(err)
		return err
	}
	fmt.Println("CSV Data Imported Successfully")
	return nil
}

func LoadProductsCSV(db *gorm.DB, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Skip header row
	_, err = reader.Read()
	if err != nil {
		return err
	}

	// Transaction for safety
	return db.Transaction(func(tx *gorm.DB) error {
		for {
			row, err := reader.Read()
			if err != nil {
				if err.Error() == "EOF" {
					break
				}
				return err
			}

			reorderLevel, err := strconv.Atoi(row[3])
			if err != nil {
				return err
			}

			product := models.Product{
				ProductID:    row[0],
				Name:         row[1],
				Category:     row[2],
				ReorderLevel: reorderLevel,
			}

			// Insert with GORM
			if err := tx.Create(&product).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func LoadPurchasesCSV(db *gorm.DB, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Skip header row
	_, err = reader.Read()
	if err != nil {
		return err
	}

	// Transaction for safety
	return db.Transaction(func(tx *gorm.DB) error {
		for {
			row, err := reader.Read()
			if err != nil {
				if err.Error() == "EOF" {
					break
				}
				return err
			}

			qty, err := strconv.Atoi(row[2])
			if err != nil {
				return err
			}

			purchaseDate, err := time.Parse("2006-01-02", row[3])
			if err != nil {
				return err
			}

			purchase := models.Purchase{
				PurchaseID:       row[0],
				ProductID:        row[1],
				QuantityReceived: qty,
				PurchaseDate:     purchaseDate,
			}

			// Insert with GORM
			if err := tx.Create(&purchase).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func LoadSalesCSV(db *gorm.DB, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Skip header row
	_, err = reader.Read()
	if err != nil {
		return err
	}

	// Transaction for safety
	return db.Transaction(func(tx *gorm.DB) error {
		for {
			row, err := reader.Read()
			if err != nil {
				if err.Error() == "EOF" {
					break
				}
				return err
			}

			qty, err := strconv.Atoi(row[2])
			if err != nil {
				return err
			}

			saleDate, err := time.Parse("2006-01-02", row[3])
			if err != nil {
				return err
			}

			sale := models.Sale{
				SaleID:       row[0],
				ProductID:    row[1],
				QuantitySold: qty,
				SaleDate:     saleDate,
			}

			// Insert with GORM
			if err := tx.Create(&sale).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// LoadWarehouseStockCSV loads warehouse stock data from a CSV file
func LoadWarehouseStockCSV(db *gorm.DB, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Skip header row
	_, err = reader.Read()
	if err != nil {
		return err
	}

	// Transaction for safety
	return db.Transaction(func(tx *gorm.DB) error {
		for {
			row, err := reader.Read()
			if err != nil {
				if err.Error() == "EOF" {
					break
				}
				return err
			}

			// Parse quantity
			qty, err := strconv.Atoi(row[2])
			if err != nil {
				return err
			}

			stock := models.WarehouseStock{
				WarehouseID:    row[0],
				ProductID:      row[1],
				QuantityOnHand: qty,
			}

			// Insert or update with GORM
			if err := tx.Save(&stock).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
