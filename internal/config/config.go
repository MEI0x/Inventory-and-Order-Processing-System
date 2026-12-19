package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	DefaultWorkers           = 4
	DefaultQueueSize         = 32
	DefaultTimeoutMS         = 500
	DefaultProductsFile      = "data/products.json"
	DefaultOrdersFile        = "data/orders.json"
	DefaultOutputDir         = "output"
	DefaultLogFile           = "output/orders.log"
	DefaultLowStockThreshold = 5
)

type Config struct {
	Workers           int
	QueueSize         int
	Timeout           time.Duration
	ProductsFile      string
	OrdersFile        string
	OutputDir         string
	LogFile           string
	LowStockThreshold int
}

func LoadFromEnv() (Config, error) {
	cfg := Config{
		Workers:           DefaultWorkers,
		QueueSize:         DefaultQueueSize,
		Timeout:           time.Duration(DefaultTimeoutMS) * time.Millisecond,
		ProductsFile:      DefaultProductsFile,
		OrdersFile:        DefaultOrdersFile,
		OutputDir:         DefaultOutputDir,
		LogFile:           DefaultLogFile,
		LowStockThreshold: DefaultLowStockThreshold,
	}

	var err error

	cfg.Workers, err = parsePositiveIntEnv("GODEPO_WORKERS", cfg.Workers)
	if err != nil {
		return Config{}, err
	}

	cfg.QueueSize, err = parsePositiveIntEnv("GODEPO_QUEUE_SIZE", cfg.QueueSize)
	if err != nil {
		return Config{}, err
	}

	timeoutMS, err := parsePositiveIntEnv("GODEPO_TIMEOUT_MS", DefaultTimeoutMS)
	if err != nil {
		return Config{}, err
	}
	cfg.Timeout = time.Duration(timeoutMS) * time.Millisecond

	cfg.LowStockThreshold, err = parseNonNegativeIntEnv("GODEPO_LOW_STOCK_THRESHOLD", cfg.LowStockThreshold)
	if err != nil {
		return Config{}, err
	}

	cfg.ProductsFile = parseStringEnv("GODEPO_PRODUCTS_FILE", cfg.ProductsFile)
	cfg.OrdersFile = parseStringEnv("GODEPO_ORDERS_FILE", cfg.OrdersFile)
	cfg.OutputDir = parseStringEnv("GODEPO_OUTPUT_DIR", cfg.OutputDir)
	cfg.LogFile = parseStringEnv("GODEPO_LOG_FILE", cfg.LogFile)

	if cfg.ProductsFile == "" {
		return Config{}, fmt.Errorf("invalid GODEPO_PRODUCTS_FILE: must not be empty")
	}
	if cfg.OrdersFile == "" {
		return Config{}, fmt.Errorf("invalid GODEPO_ORDERS_FILE: must not be empty")
	}
	if cfg.OutputDir == "" {
		return Config{}, fmt.Errorf("invalid GODEPO_OUTPUT_DIR: must not be empty")
	}
	if cfg.LogFile == "" {
		return Config{}, fmt.Errorf("invalid GODEPO_LOG_FILE: must not be empty")
	}

	return cfg, nil
}

func parseStringEnv(key, fallback string) string {
	val, ok := os.LookupEnv(key)
	if !ok || val == "" {
		return fallback
	}
	return val
}

func parsePositiveIntEnv(key string, fallback int) (int, error) {
	val, ok := os.LookupEnv(key)
	if !ok || val == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(val)
	if err != nil {
		return 0, fmt.Errorf("invalid %s (%q): must be a positive integer: %w", key, val, err)
	}
	if parsed <= 0 {
		return 0, fmt.Errorf("invalid %s (%d): must be greater than zero", key, parsed)
	}
	return parsed, nil
}

func parseNonNegativeIntEnv(key string, fallback int) (int, error) {
	val, ok := os.LookupEnv(key)
	if !ok || val == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(val)
	if err != nil {
		return 0, fmt.Errorf("invalid %s (%q): must be a non-negative integer: %w", key, val, err)
	}
	if parsed < 0 {
		return 0, fmt.Errorf("invalid %s (%d): must not be negative", key, parsed)
	}
	return parsed, nil
}
