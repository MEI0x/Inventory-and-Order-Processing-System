package main

import (
	"fmt"
	"os"

	"github.com/MEI0x/Inventory-and-Order-Processing-System/internal/config"
	"github.com/MEI0x/Inventory-and-Order-Processing-System/internal/inventory"
	repoio "github.com/MEI0x/Inventory-and-Order-Processing-System/internal/io"
	"github.com/MEI0x/Inventory-and-Order-Processing-System/internal/payment"
	"github.com/MEI0x/Inventory-and-Order-Processing-System/internal/processor"
	"github.com/MEI0x/Inventory-and-Order-Processing-System/internal/ui"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.LoadFromEnv()
	if err != nil {
		return err
	}

	products, err := repoio.LoadProducts(cfg.ProductsFile)
	if err != nil {
		return err
	}

	store, err := inventory.NewStore(products)
	if err != nil {
		return err
	}

	registry := payment.NewRegistry(
		payment.NewCreditCardPayer("4242"),
		payment.NewBankTransferPayer("TR01"),
		payment.NewWalletPayer(500.00),
	)

	fileStore := repoio.NewFileStore(cfg.LogFile)

	pool, err := processor.NewPool(
		processor.PoolConfig{
			Workers:   cfg.Workers,
			QueueSize: cfg.QueueSize,
			Timeout:   cfg.Timeout,
		},
		store,
		registry,
		fileStore,
	)
	if err != nil {
		return err
	}

	app := ui.NewMenuApp(
		store,
		pool,
		cfg.OrdersFile,
		cfg.OutputDir,
		cfg.LowStockThreshold,
		os.Stdin,
		os.Stdout,
	)

	app.Run()
	return nil
}
