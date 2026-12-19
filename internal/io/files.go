package io

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/MEI0x/Inventory-and-Order-Processing-System/internal/domain"
)

type FileStore struct {
	logMu   sync.Mutex
	logPath string
}

func NewFileStore(logPath string) *FileStore {
	return &FileStore{
		logPath: logPath,
	}
}

func LoadProducts(path string) ([]domain.Product, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read products file %q: %w", path, err)
	}

	var products []domain.Product
	if err := json.Unmarshal(data, &products); err != nil {
		return nil, fmt.Errorf("invalid JSON in products file %q: %w", path, err)
	}
	if len(products) == 0 {
		return nil, fmt.Errorf("products file %q contains no products", path)
	}

	return products, nil
}

func LoadOrders(path string) ([]domain.Order, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read orders file %q: %w", path, err)
	}

	var orders []domain.Order
	if err := json.Unmarshal(data, &orders); err != nil {
		return nil, fmt.Errorf("invalid JSON in orders file %q: %w", path, err)
	}

	return orders, nil
}

func EnsureDir(dir string) error {
	if err := os.MkdirAll(dir, 0750); err != nil {
		return fmt.Errorf("failed to create directory %q: %w", dir, err)
	}
	return nil
}

func WriteJSONFile(path string, payload any) error {
	if err := EnsureDir(filepath.Dir(path)); err != nil {
		return err
	}

	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to encode JSON for %q: %w", path, err)
	}
	data = append(data, '\n')

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("failed to write file %q: %w", path, err)
	}
	return nil
}

// AppendOrderLog appends a single timestamped entry for a processed order.
func (f *FileStore) AppendOrderLog(res domain.OrderResult, order domain.Order) error {
	f.logMu.Lock()
	defer f.logMu.Unlock()

	if err := EnsureDir(filepath.Dir(f.logPath)); err != nil {
		return err
	}

	file, err := os.OpenFile(f.logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return fmt.Errorf("failed to open order log %q: %w", f.logPath, err)
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			// Surface close errors only if no prior write error occurred via caller handling.
			_ = closeErr
		}
	}()

	ts := res.ProcessedAt.UTC().Format(time.RFC3339)
	line := fmt.Sprintf("%s | order=%s | customer=%s | method=%s | status=%s | amount=%.2f | duration=%s | reason=%s\n",
		ts,
		order.ID,
		order.CustomerName,
		order.PaymentMethod,
		res.Status,
		res.TotalAmount,
		res.Duration.Round(time.Microsecond),
		res.Reason,
	)

	if _, err := file.WriteString(line); err != nil {
		return fmt.Errorf("failed to append to order log %q: %w", f.logPath, err)
	}
	return nil
}
