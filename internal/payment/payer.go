package payment

import (
	"fmt"
	"strings"
	"sync"
)

type Payer interface {
	Method() string
	Pay(amount float64) (float64, error)
}

type basePayer struct {
	method  string
	feeRate float64
	flatFee float64
}

func (b basePayer) Method() string {
	return b.method
}

func (b basePayer) calculateCharge(amount float64) (float64, error) {
	if amount < 0 {
		return 0, fmt.Errorf("payment amount cannot be negative: %.2f", amount)
	}
	fee := amount*b.feeRate + b.flatFee
	return amount + fee, nil
}

type CreditCardPayer struct {
	basePayer
	CardLast4 string
}

func NewCreditCardPayer(cardLast4 string) *CreditCardPayer {
	return &CreditCardPayer{
		basePayer: basePayer{
			method:  "credit_card",
			feeRate: 0.02,
			flatFee: 0.25,
		},
		CardLast4: cardLast4,
	}
}

func (c *CreditCardPayer) Pay(amount float64) (float64, error) {
	charged, err := c.calculateCharge(amount)
	if err != nil {
		return 0, err
	}
	return charged, nil
}

type BankTransferPayer struct {
	basePayer
	BankCode string
}

func NewBankTransferPayer(bankCode string) *BankTransferPayer {
	return &BankTransferPayer{
		basePayer: basePayer{
			method:  "bank_transfer",
			feeRate: 0.005,
			flatFee: 0.00,
		},
		BankCode: bankCode,
	}
}

func (b *BankTransferPayer) Pay(amount float64) (float64, error) {
	charged, err := b.calculateCharge(amount)
	if err != nil {
		return 0, err
	}
	return charged, nil
}

type WalletPayer struct {
	basePayer
	mu      sync.Mutex
	balance float64
}

func NewWalletPayer(initialBalance float64) *WalletPayer {
	return &WalletPayer{
		basePayer: basePayer{
			method:  "wallet",
			feeRate: 0.0,
			flatFee: 0.0,
		},
		balance: initialBalance,
	}
}

func (w *WalletPayer) Pay(amount float64) (float64, error) {
	charged, err := w.calculateCharge(amount)
	if err != nil {
		return 0, err
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	if w.balance < charged {
		return 0, fmt.Errorf("insufficient wallet balance: have %.2f, need %.2f", w.balance, charged)
	}
	w.balance -= charged
	return charged, nil
}

func (w *WalletPayer) Balance() float64 {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.balance
}

type Registry struct {
	payers map[string]Payer
}

func NewRegistry(payers ...Payer) *Registry {
	r := &Registry{
		payers: make(map[string]Payer, len(payers)),
	}
	for _, p := range payers {
		if p == nil {
			continue
		}
		key := normalizeMethod(p.Method())
		if key != "" {
			r.payers[key] = p
		}
	}
	return r
}

func (r *Registry) Get(method string) (Payer, bool) {
	if r == nil {
		return nil, false
	}
	p, ok := r.payers[normalizeMethod(method)]
	return p, ok
}

func (r *Registry) HasMethod(method string) bool {
	_, ok := r.Get(method)
	return ok
}

func normalizeMethod(method string) string {
	return strings.ToLower(strings.TrimSpace(method))
}
