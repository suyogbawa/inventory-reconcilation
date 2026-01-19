package models

type AnomalyReportModel struct {
	ProductID       string `json:"product_id"`
	Name            string `json:"name"`
	ExpectedClosing int    `json:"expected_closing"`
	ActualClosing   int    `json:"actual_closing"` // This is Quantity On Hand
	Difference      int    `json:"difference"`
	IsAnomaly       bool   `json:"is_anomaly"`
	IsLowStock      bool   `json:"is_low_stock"`
}
