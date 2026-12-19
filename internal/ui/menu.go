package ui

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/MEI0x/Inventory-and-Order-Processing-System/internal/domain"
	repoio "github.com/MEI0x/Inventory-and-Order-Processing-System/internal/io"
)

type CatalogView interface {
	ListSorted() []domain.Product
	CategoryStockValues() []domain.CategoryValue
	LowStock(threshold int) []domain.Product
	GetProduct(id string) (domain.Product, bool)
}

type OrderRunner interface {
	ProcessOrders(ctx context.Context, orders []domain.Order) ([]domain.OrderResult, []error)
}

type MenuApp struct {
	catalog           CatalogView
	runner            OrderRunner
	ordersFile        string
	outputDir         string
	lowStockThreshold int
	in                io.Reader
	out               io.Writer
}

func NewMenuApp(
	catalog CatalogView,
	runner OrderRunner,
	ordersFile string,
	outputDir string,
	lowStockThreshold int,
	in io.Reader,
	out io.Writer,
) *MenuApp {
	if in == nil {
		in = os.Stdin
	}
	if out == nil {
		out = os.Stdout
	}
	return &MenuApp{
		catalog:           catalog,
		runner:            runner,
		ordersFile:        ordersFile,
		outputDir:         outputDir,
		lowStockThreshold: lowStockThreshold,
		in:                in,
		out:               out,
	}
}

func (a *MenuApp) Run() {
	scanner := bufio.NewScanner(a.in)

	for {
		a.printMenu()
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Fprintf(a.out, "Input error: %v\n", err)
			}
			a.writeFinalReports()
			return
		}

		choice := strings.TrimSpace(scanner.Text())
		switch choice {
		case "1":
			a.handleListProducts()
		case "2":
			a.handleCategorySummary()
		case "3":
			a.handleLowStock()
		case "4":
			a.handleProcessOrders()
		case "5":
			a.writeFinalReports()
			fmt.Fprintln(a.out, "Exiting godepo. Goodbye.")
			return
		default:
			fmt.Fprintf(a.out, "Invalid option %q. Please choose a number from 1 to 5.\n\n", choice)
		}
	}
}

func (a *MenuApp) printMenu() {
	fmt.Fprintln(a.out, "=== godepo Inventory & Order System ===")
	fmt.Fprintln(a.out, "1. List all products (sorted by category, then name)")
	fmt.Fprintln(a.out, "2. View stock value by category")
	fmt.Fprintln(a.out, "3. List low-stock products")
	fmt.Fprintln(a.out, "4. Process orders from file")
	fmt.Fprintln(a.out, "5. Exit")
	fmt.Fprint(a.out, "Select an option: ")
}

func (a *MenuApp) handleListProducts() {
	products := a.catalog.ListSorted()
	if len(products) == 0 {
		fmt.Fprintln(a.out, "No products available.")
		fmt.Fprintln(a.out)
		return
	}

	fmt.Fprintln(a.out, "\n--- Products ---")
	for _, p := range products {
		fmt.Fprintf(a.out, "[%s] %-14s | %-24s | Price: %8.2f | Stock: %3d\n",
			p.Category, p.ID, p.Name, p.Price, p.Stock)
	}
	fmt.Fprintln(a.out)
}

func (a *MenuApp) handleCategorySummary() {
	values := a.catalog.CategoryStockValues()
	if len(values) == 0 {
		fmt.Fprintln(a.out, "No category stock data available.")
		fmt.Fprintln(a.out)
		return
	}

	fmt.Fprintln(a.out, "\n--- Stock Value by Category ---")
	var grandTotal float64
	for _, cv := range values {
		fmt.Fprintf(a.out, "%-16s : %10.2f\n", cv.Category, cv.Value)
		grandTotal += cv.Value
	}
	fmt.Fprintf(a.out, "%-16s : %10.2f\n\n", "Total", grandTotal)
}

func (a *MenuApp) handleLowStock() {
	low := a.catalog.LowStock(a.lowStockThreshold)
	fmt.Fprintf(a.out, "\n--- Low Stock (< %d) ---\n", a.lowStockThreshold)
	if len(low) == 0 {
		fmt.Fprintln(a.out, "All products are at or above the low-stock threshold.")
		fmt.Fprintln(a.out)
		return
	}

	for _, p := range low {
		fmt.Fprintf(a.out, "%-14s | %-24s | Category: %-12s | Stock: %d\n",
			p.ID, p.Name, p.Category, p.Stock)
	}
	fmt.Fprintln(a.out)
}

func (a *MenuApp) handleProcessOrders() {
	orders, err := repoio.LoadOrders(a.ordersFile)
	if err != nil {
		fmt.Fprintf(a.out, "Error loading orders: %v\n\n", err)
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	fmt.Fprintf(a.out, "\nProcessing %d orders (press Ctrl+C to stop taking new orders and finish in-flight orders)...\n", len(orders))
	results, logErrs := a.runner.ProcessOrders(ctx, orders)

	var completed, failed, timedOut int
	revenueByCategory := make(map[string]float64)
	failureReasons := make(map[string]int)

	for _, res := range results {
		switch res.Status {
		case domain.StatusCompleted:
			completed++
			orderRevenue := a.computeOrderRevenueByCategory(orders, res.OrderID)
			for cat, amt := range orderRevenue {
				revenueByCategory[cat] += amt
			}
			fmt.Fprintf(a.out, "  [COMPLETED] %s | Amount: %.2f | %s\n", res.OrderID, res.TotalAmount, res.Duration.Round(time.Millisecond))
		case domain.StatusTimedOut:
			timedOut++
			reason := res.Reason
			if reason == "" {
				reason = "order_timeout"
			}
			failureReasons[reason]++
			fmt.Fprintf(a.out, "  [TIMED OUT] %s | Reason: %s | %s\n", res.OrderID, reason, res.Duration.Round(time.Millisecond))
		default:
			failed++
			reason := res.Reason
			if reason == "" {
				reason = "unknown_error"
			}
			failureReasons[reason]++
			fmt.Fprintf(a.out, "  [FAILED]    %s | Reason: %s | %s\n", res.OrderID, reason, res.Duration.Round(time.Millisecond))
		}
	}

	for _, logErr := range logErrs {
		fmt.Fprintf(a.out, "Log warning: %v\n", logErr)
	}

	report := domain.SummaryReport{
		GeneratedAt:       time.Now().UTC(),
		TotalOrders:       len(results),
		CompletedOrders:   completed,
		FailedOrders:      failed,
		TimedOutOrders:    timedOut,
		RevenueByCategory: revenueByCategory,
		FailureReasons:    failureReasons,
	}

	if err := repoio.WriteJSONFile(filepath.Join(a.outputDir, "report.json"), report); err != nil {
		fmt.Fprintf(a.out, "Error writing summary report: %v\n", err)
	}
	a.writeStockSnapshot()

	fmt.Fprintf(a.out, "\nSummary: Total=%d, Completed=%d, Failed=%d, TimedOut=%d\n\n",
		report.TotalOrders, report.CompletedOrders, report.FailedOrders, report.TimedOutOrders)
}

func (a *MenuApp) computeOrderRevenueByCategory(orders []domain.Order, orderID string) map[string]float64 {
	byCat := make(map[string]float64)
	for _, ord := range orders {
		if ord.ID != orderID {
			continue
		}
		for _, item := range ord.Items {
			prod, ok := a.catalog.GetProduct(item.ProductID)
			if !ok {
				continue
			}
			byCat[prod.Category] += prod.Price * float64(item.Quantity)
		}
		break
	}
	return byCat
}

func (a *MenuApp) writeStockSnapshot() {
	snapshot := domain.StockSnapshot{
		GeneratedAt: time.Now().UTC(),
		Products:    a.catalog.ListSorted(),
	}
	if err := repoio.WriteJSONFile(filepath.Join(a.outputDir, "stock.json"), snapshot); err != nil {
		fmt.Fprintf(a.out, "Error writing stock snapshot: %v\n", err)
	}
}

func (a *MenuApp) writeFinalReports() {
	a.writeStockSnapshot()
	reportPath := filepath.Join(a.outputDir, "report.json")
	if _, err := os.Stat(reportPath); os.IsNotExist(err) {
		emptyReport := domain.SummaryReport{
			GeneratedAt:       time.Now().UTC(),
			RevenueByCategory: map[string]float64{},
			FailureReasons:    map[string]int{},
		}
		if writeErr := repoio.WriteJSONFile(reportPath, emptyReport); writeErr != nil {
			fmt.Fprintf(a.out, "Error writing final report: %v\n", writeErr)
		}
	}
}
