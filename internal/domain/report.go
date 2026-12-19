package domain

import "time"

type CategoryValue struct {
	Category string  `json:"category"`
	Value    float64 `json:"value"`
}

type StockSnapshot struct {
	GeneratedAt time.Time `json:"generated_at"`
	Products    []Product `json:"products"`
}

type SummaryReport struct {
	GeneratedAt       time.Time          `json:"generated_at"`
	TotalOrders       int                `json:"total_orders"`
	CompletedOrders   int                `json:"completed_orders"`
	FailedOrders      int                `json:"failed_orders"`
	TimedOutOrders    int                `json:"timed_out_orders"`
	RevenueByCategory map[string]float64 `json:"revenue_by_category"`
	FailureReasons    map[string]int     `json:"failure_reasons"`
}
