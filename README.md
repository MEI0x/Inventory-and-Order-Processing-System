# Inventory and Order Processing System

A command-line Inventory and Order Processing System written in Go using only the standard library. It supports reading products and orders from JSON files, processing orders concurrently and writing a daily report and error handling without crashing.

# Project Structure

```text
godepo/
├── go.mod
├── README.md
├── .gitignore
├── .gitattributes
├── cmd/
│   └── godepo/
│       └── main.go              # Wires config, stores, payments, workers, signal handling, CLI
├── data/
│   ├── products.json            # Sample catalog 
│   └── orders.json              # Sample orders 
└── internal/
    ├── config/
    │   └── config.go            # Env var parsing with defaults and validation 
    ├── domain/
    │   ├── product.go           # Product model & validation helpers 
    │   ├── order.go             # Order, OrderItem, OrderResult, status & failure reasons 
    │   └── report.go            # Stock snapshot & daily summary report structs 
    ├── inventory/
    │   └── store.go             # Thread-safe product catalog, reserve/release stock, queries 
    ├── payment/
    │   └── payer.go             # Payer interface, embedded base fee logic, card/bank/wallet methods
    ├── processor/
    │   └── worker.go            # Concurrent worker pool, channels, timeout, panic recovery, Ctrl+C drain 
    ├── io/
    │   └── files.go             # JSON load/save, output dir creation, timestamped order log appender 
    └── ui/
        └── menu.go              # Numbered CLI menu, output formatting
```


# How to Run and Verify
Run all commands from the project root (godepo/):

# Run the interactive CLI application
go run ./cmd/godepo

# Run static analysis
go vet ./...

# Verify formatting
gofmt -l .
