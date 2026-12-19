package processor

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/MEI0x/Inventory-and-Order-Processing-System/internal/domain"
	"github.com/MEI0x/Inventory-and-Order-Processing-System/internal/payment"
)

// InventoryManager abstracts thread-safe stock lookup, reservation, and rollback.
type InventoryManager interface {
	HasProduct(id string) bool
	GetProduct(id string) (domain.Product, bool)
	Reserve(items []domain.OrderItem) (float64, error)
	Release(items []domain.OrderItem)
}

// PaymentLookup resolves a payment method name to a Payer implementation.
type PaymentLookup interface {
	Get(method string) (payment.Payer, bool)
	HasMethod(method string) bool
}

// OrderLogSink records each processed order as it completes.
type OrderLogSink interface {
	AppendOrderLog(res domain.OrderResult, order domain.Order) error
}

type PoolConfig struct {
	Workers   int
	QueueSize int
	Timeout   time.Duration
}

type Pool struct {
	cfg       PoolConfig
	inventory InventoryManager
	payments  PaymentLookup
	logSink   OrderLogSink
}

func NewPool(cfg PoolConfig, inv InventoryManager, pay PaymentLookup, logSink OrderLogSink) (*Pool, error) {
	if cfg.Workers <= 0 {
		return nil, fmt.Errorf("worker count must be greater than zero")
	}
	if cfg.QueueSize <= 0 {
		return nil, fmt.Errorf("queue size must be greater than zero")
	}
	if cfg.Timeout <= 0 {
		return nil, fmt.Errorf("order timeout must be greater than zero")
	}
	if inv == nil {
		return nil, fmt.Errorf("inventory manager must not be nil")
	}
	if pay == nil {
		return nil, fmt.Errorf("payment registry must not be nil")
	}

	return &Pool{
		cfg:       cfg,
		inventory: inv,
		payments:  pay,
		logSink:   logSink,
	}, nil
}

// ProcessOrders enqueues orders into a buffered channel, processes them across N workers,
// stops accepting new orders when runCtx is canceled (e.g., Ctrl+C), drains in-flight work,
// and returns all produced OrderResults along with any logging errors.
func (p *Pool) ProcessOrders(runCtx context.Context, orders []domain.Order) ([]domain.OrderResult, []error) {
	jobs := make(chan domain.Order, p.cfg.QueueSize)
	results := make(chan domain.OrderResult, len(orders))

	var logMu sync.Mutex
	var logErrs []error

	var wg sync.WaitGroup
	for i := 0; i < p.cfg.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for order := range jobs {
				res := p.processSingleWithTimeout(order)
				if p.logSink != nil {
					if err := p.logSink.AppendOrderLog(res, order); err != nil {
						logMu.Lock()
						logErrs = append(logErrs, fmt.Errorf("order %s log error: %w", order.ID, err))
						logMu.Unlock()
					}
				}
				results <- res
			}
		}()
	}

	// Enqueue orders until finished or canceled via Ctrl+C.
	for _, ord := range orders {
		select {
		case <-runCtx.Done():
			// Stop enqueueing new orders once shutdown is requested; already queued/in-flight orders drain.
			goto doneEnqueue
		case jobs <- ord:
		}
	}

doneEnqueue:
	close(jobs)
	wg.Wait()
	close(results)

	collected := make([]domain.OrderResult, 0, len(orders))
	for res := range results {
		collected = append(collected, res)
	}
	return collected, logErrs
}

func (p *Pool) processSingleWithTimeout(order domain.Order) (res domain.OrderResult) {
	start := time.Now()
	res = domain.OrderResult{
		OrderID:     order.ID,
		ProcessedAt: start,
	}

	// Recover from any panic inside a single order so other orders keep running.
	defer func() {
		if r := recover(); r != nil {
			res.Status = domain.StatusFailed
			res.Reason = fmt.Sprintf("panic recovered: %v", r)
			res.Duration = time.Since(start)
		}
	}()

	type outcome struct {
		subtotal float64
		err      error
		reason   string
	}

	done := make(chan outcome, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				done <- outcome{
					err:    fmt.Errorf("panic while processing order %s: %v", order.ID, r),
					reason: "panic_recovered",
				}
			}
		}()

		if err := domain.ValidateOrderStructure(order, p.inventory.HasProduct, p.payments.HasMethod); err != nil {
			done <- outcome{err: err, reason: "invalid_order"}
			return
		}

		subtotal, err := p.inventory.Reserve(order.Items)
		if err != nil {
			done <- outcome{err: err, reason: "insufficient_stock"}
			return
		}

		payer, ok := p.payments.Get(order.PaymentMethod)
		if !ok {
			p.inventory.Release(order.Items)
			done <- outcome{
				err:    fmt.Errorf("unknown payment method: %s", order.PaymentMethod),
				reason: "unknown_payment_method",
			}
			return
		}

		if _, err := payer.Pay(subtotal); err != nil {
			// Release reserved stock if payment fails.
			p.inventory.Release(order.Items)
			done <- outcome{
				err:    fmt.Errorf("payment failed: %w", err),
				reason: "payment_failed",
			}
			return
		}

		done <- outcome{subtotal: subtotal}
	}()

	timer := time.NewTimer(p.cfg.Timeout)
	defer timer.Stop()

	select {
	case out := <-done:
		res.Duration = time.Since(start)
		if out.err != nil {
			res.Status = domain.StatusFailed
			res.Reason = out.reason
			return res
		}
		res.Status = domain.StatusCompleted
		res.TotalAmount = out.subtotal
		return res

	case <-timer.C:
		res.Duration = time.Since(start)
		res.Status = domain.StatusTimedOut
		res.Reason = "order_timeout"
		return res
	}
}
