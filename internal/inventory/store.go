package inventory

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/MEI0x/Inventory-and-Order-Processing-System/internal/domain"
)

type Store struct {
	mu       sync.RWMutex
	products map[string]domain.Product
}

func NewStore(products []domain.Product) (*Store, error) {
	s := &Store{
		products: make(map[string]domain.Product, len(products)),
	}
	for _, p := range products {
		if err := p.Validate(); err != nil {
			return nil, err
		}
		if _, exists := s.products[p.ID]; exists {
			return nil, fmt.Errorf("duplicate product ID %q", p.ID)
		}
		s.products[p.ID] = p
	}
	return s, nil
}

// HasProduct reports whether a product ID exists in the catalog.
func (s *Store) HasProduct(id string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, ok := s.products[id]
	return ok
}

// GetProduct returns a copy of the product by ID, or false if not found.
func (s *Store) GetProduct(id string) (domain.Product, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	p, ok := s.products[id]
	return p, ok
}

// ListSorted returns all products sorted by category (case-insensitive) and then name.
func (s *Store) ListSorted() []domain.Product {
	s.mu.RLock()
	list := make([]domain.Product, 0, len(s.products))
	for _, p := range s.products {
		list = append(list, p)
	}
	s.mu.RUnlock()

	sort.Slice(list, func(i, j int) bool {
		catI := strings.ToLower(list[i].Category)
		catJ := strings.ToLower(list[j].Category)
		if catI != catJ {
			return catI < catJ
		}
		nameI := strings.ToLower(list[i].Name)
		nameJ := strings.ToLower(list[j].Name)
		if nameI != nameJ {
			return nameI < nameJ
		}
		return list[i].ID < list[j].ID
	})

	return list
}

// CategoryStockValues returns total stock monetary value per category, sorted by category.
func (s *Store) CategoryStockValues() []domain.CategoryValue {
	s.mu.RLock()
	totals := make(map[string]float64)
	for _, p := range s.products {
		totals[p.Category] += p.StockValue()
	}
	s.mu.RUnlock()

	out := make([]domain.CategoryValue, 0, len(totals))
	for cat, val := range totals {
		out = append(out, domain.CategoryValue{
			Category: cat,
			Value:    val,
		})
	}

	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Category) < strings.ToLower(out[j].Category)
	})
	return out
}

// LowStock returns products whose current stock is strictly below threshold, sorted by stock then name.
func (s *Store) LowStock(threshold int) []domain.Product {
	s.mu.RLock()
	low := make([]domain.Product, 0)
	for _, p := range s.products {
		if p.Stock < threshold {
			low = append(low, p)
		}
	}
	s.mu.RUnlock()

	sort.Slice(low, func(i, j int) bool {
		if low[i].Stock != low[j].Stock {
			return low[i].Stock < low[j].Stock
		}
		return strings.ToLower(low[i].Name) < strings.ToLower(low[j].Name)
	})
	return low
}

// Reserve attempts to deduct quantities for all items atomically.
// If any item is missing or lacks stock, no stock is modified and an error is returned.
func (s *Store) Reserve(items []domain.OrderItem) (float64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var total float64
	for _, item := range items {
		p, ok := s.products[item.ProductID]
		if !ok {
			return 0, fmt.Errorf("product not found: %s", item.ProductID)
		}
		if item.Quantity <= 0 {
			return 0, fmt.Errorf("invalid quantity %d for product %s", item.Quantity, item.ProductID)
		}
		if p.Stock < item.Quantity {
			return 0, fmt.Errorf("insufficient stock for %s (%s): have %d, need %d", p.ID, p.Name, p.Stock, item.Quantity)
		}
		total += p.Price * float64(item.Quantity)
	}

	for _, item := range items {
		p := s.products[item.ProductID]
		p.Stock -= item.Quantity
		s.products[item.ProductID] = p
	}

	return total, nil
}

// Release restores previously reserved stock quantities (for example when payment fails).
func (s *Store) Release(items []domain.OrderItem) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, item := range items {
		p, ok := s.products[item.ProductID]
		if !ok {
			// Skip unknown IDs during rollback so partial rollbacks remain safe.
			continue
		}
		p.Stock += item.Quantity
		s.products[item.ProductID] = p
	}
}
