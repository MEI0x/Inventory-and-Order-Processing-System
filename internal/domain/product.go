package domain

import (
	"fmt"
	"strings"
)

type Product struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Price    float64 `json:"price"`
	Stock    int     `json:"stock"`
}

func (p Product) Validate() error {
	if strings.TrimSpace(p.ID) == "" {
		return fmt.Errorf("product ID must not be empty")
	}
	if strings.TrimSpace(p.Name) == "" {
		return fmt.Errorf("product %q name must not be empty", p.ID)
	}
	if strings.TrimSpace(p.Category) == "" {
		return fmt.Errorf("product %q category must not be empty", p.ID)
	}
	if p.Price < 0 {
		return fmt.Errorf("product %q price cannot be negative", p.ID)
	}
	if p.Stock < 0 {
		return fmt.Errorf("product %q stock cannot be negative", p.ID)
	}
	return nil
}

func (p Product) StockValue() float64 {
	return p.Price * float64(p.Stock)
}
