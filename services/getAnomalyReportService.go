package services

import (
	"inventory-reconsilation/config"
	"inventory-reconsilation/models"
	"math"
)

func GetAnomalyReport(month string) ([]models.AnomalyReportModel, error) {
	var reports []models.AnomalyReportModel

	// 1. Get all Products and their TOTAL current stock (sum across warehouses)
	var products []models.Product
	config.DB.Find(&products)

	for _, p := range products {
		// Calculate Total Current Stock (Quantity On Hand)
		var totalStock int64
		config.DB.Model(&models.WarehouseStock{}).
			Where("product_id = ?", p.ProductID).
			Select("COALESCE(SUM(quantity_on_hand), 0)").
			Scan(&totalStock)

		// Calculate Total Purchases in the Month
		var purchased int64
		config.DB.Model(&models.Purchase{}).
			Where("product_id = ? AND DATE_FORMAT(purchase_date, '%Y-%m') = ?", p.ProductID, month).
			Select("COALESCE(SUM(quantity_received), 0)").
			Scan(&purchased)

		// Calculate Total Sales in the Month
		var sold int64
		config.DB.Model(&models.Sale{}).
			Where("product_id = ? AND DATE_FORMAT(sale_date, '%Y-%m') = ?", p.ProductID, month).
			Select("COALESCE(SUM(quantity_sold), 0)").
			Scan(&sold)

		// LOGIC IMPLEMENTATION
		// Since we don't have a historical "Opening Stock" table, we derive it:
		// Opening = Current - Purchased + Sold
		opening := int(totalStock) - int(purchased) + int(sold)

		// Expected Closing = Opening + Purchased - Sold
		expectedClosing := opening + int(purchased) - int(sold)

		currentStock := int(totalStock)
		difference := int(math.Abs(float64(expectedClosing - currentStock)))

		// Create Flags
		isAnomaly := difference > 5
		isLowStock := currentStock < p.ReorderLevel

		// Append to report
		reports = append(reports, models.AnomalyReportModel{
			ProductID:       p.ProductID,
			Name:            p.Name,
			ExpectedClosing: expectedClosing,
			ActualClosing:   currentStock,
			Difference:      difference,
			IsAnomaly:       isAnomaly,
			IsLowStock:      isLowStock,
		})
	}
	return reports, nil
}
