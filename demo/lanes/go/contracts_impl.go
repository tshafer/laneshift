package main

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"os"
	"sync"

	"laneshift-demo-go/contracts"
)

// Billing implements the generated billing.invoice.* handler interfaces over an in-memory copy of
// contracts/seed.json (the PHP and Rust lanes load the same file). Per process, not persisted.
type billing struct {
	mu   sync.Mutex
	rows []invoiceRow
}

type invoiceRow struct {
	ID       int64     `json:"id"`
	Number   string    `json:"number"`
	Customer string    `json:"customer"`
	Status   string    `json:"status"`
	Note     *string   `json:"note"`
	IssuedOn string    `json:"issued_on"`
	Lines    []lineRow `json:"lines"`
}

type lineRow = contracts.LineItem

func newBilling() *billing {
	// cwd is demo/ under run.sh and demo/lanes/go under `go test`
	paths := []string{os.Getenv("CONTRACTS_SEED"), "contracts/seed.json", "../../contracts/seed.json"}
	for _, p := range paths {
		if p == "" {
			continue
		}
		if b, err := os.ReadFile(p); err == nil {
			s := &billing{}
			if json.Unmarshal(b, &s.rows) == nil {
				return s
			}
		}
	}
	panic("contracts seed.json not found; set CONTRACTS_SEED")
}

func registerContracts(mux *http.ServeMux) {
	b := newBilling()
	contracts.RegisterFindInvoice(mux, findH{b})
	contracts.RegisterListInvoices(mux, listH{b})
	contracts.RegisterCreateInvoice(mux, createH{b})
}

func total(lines []lineRow) (t int64) {
	for _, l := range lines {
		t += l.Qty * l.UnitCents
	}
	return
}

// The three interfaces all name their method Handle, so each gets its own receiver type.
func (b *billing) find(id int64) (invoiceRow, bool) {
	for _, r := range b.rows {
		if r.ID == id {
			return r, true
		}
	}
	return invoiceRow{}, false
}

type findH struct{ b *billing }
type listH struct{ b *billing }
type createH struct{ b *billing }

func (h findH) Handle(_ context.Context, req contracts.FindInvoiceRequest) (contracts.FindInvoiceResponse, error) {
	h.b.mu.Lock()
	defer h.b.mu.Unlock()
	r, ok := h.b.find(req.ID)
	if !ok {
		return contracts.FindInvoiceResponse{}, contracts.ErrInvoiceNotFound
	}
	return contracts.FindInvoiceResponse{ID: r.ID, Number: r.Number, Customer: r.Customer, Status: contracts.InvoiceStatus(r.Status),
		TotalCents: total(r.Lines), Note: r.Note, IssuedOn: r.IssuedOn, Lines: r.Lines}, nil
}

func (h listH) Handle(_ context.Context, req contracts.ListInvoicesRequest) (contracts.ListInvoicesResponse, error) {
	h.b.mu.Lock()
	defer h.b.mu.Unlock()
	var rows []invoiceRow
	for _, r := range h.b.rows {
		if req.Status == nil || string(*req.Status) == r.Status {
			rows = append(rows, r)
		}
	}
	n := int64(len(rows))
	from := min((req.Page-1)*req.PerPage, n)
	to := min(from+req.PerPage, n)
	out := contracts.ListInvoicesResponse{Meta: contracts.PageMeta{CurrentPage: req.Page, PerPage: req.PerPage, Total: n,
		LastPage: max(1, int64(math.Ceil(float64(n)/float64(req.PerPage))))}}
	for _, r := range rows[from:to] {
		out.Data = append(out.Data, contracts.InvoiceSummary{ID: r.ID, Number: r.Number, Customer: r.Customer,
			Status: contracts.InvoiceStatus(r.Status), TotalCents: total(r.Lines)})
	}
	return out, nil
}

func (h createH) Handle(_ context.Context, req contracts.CreateInvoiceRequest) (contracts.CreateInvoiceResponse, error) {
	h.b.mu.Lock()
	defer h.b.mu.Unlock()
	var id int64
	for _, r := range h.b.rows {
		if r.Customer == req.Customer && r.Status == "open" {
			return contracts.CreateInvoiceResponse{}, contracts.ErrInvoiceDuplicate
		}
		id = max(id, r.ID)
	}
	id++
	lines := make([]lineRow, len(req.Lines))
	for i, l := range req.Lines {
		lines[i] = lineRow{Sku: l.Sku, Qty: l.Qty, UnitCents: l.UnitCents}
	}
	row := invoiceRow{ID: id, Number: fmt.Sprintf("INV-%04d", id), Customer: req.Customer, Status: "draft", Note: req.Note, IssuedOn: "2026-06-01", Lines: lines}
	// not persisted: PHP's per-request process could not share the row, and the three lanes must answer alike
	return contracts.CreateInvoiceResponse{ID: id, Number: row.Number, Status: contracts.InvoiceStatusDraft, TotalCents: total(lines)}, nil
}
