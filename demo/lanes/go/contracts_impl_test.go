package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func call(t *testing.T, method, url, body string) (int, map[string]any) {
	t.Helper()
	mux := http.NewServeMux()
	registerContracts(mux)
	r := httptest.NewRequest(method, url, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	var out map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("%s %s: bad json %q", method, url, w.Body.String())
	}
	return w.Code, out
}

func TestFind(t *testing.T) {
	code, b := call(t, "GET", "/api/billing/invoices/1", "")
	if code != 200 || b["number"] != "INV-0001" || b["total_cents"].(float64) != 7999 || b["note"] != nil || len(b["lines"].([]any)) != 2 {
		t.Fatalf("find: %d %v", code, b)
	}
	code, b = call(t, "GET", "/api/billing/invoices/99", "")
	if code != 404 || b["code"] != "invoice.not_found" || b["message"] != "Invoice 99 was not found." {
		t.Fatalf("404: %d %v", code, b)
	}
	if code, b = call(t, "GET", "/api/billing/invoices/0", ""); code != 422 || b["errors"] == nil {
		t.Fatalf("id=0 should 422: %d %v", code, b)
	}
}

func TestList(t *testing.T) {
	code, b := call(t, "GET", "/api/billing/invoices?per_page=3&page=2", "")
	meta := b["meta"].(map[string]any)
	if code != 200 || len(b["data"].([]any)) != 3 || meta["total"].(float64) != 7 || meta["last_page"].(float64) != 3 || meta["current_page"].(float64) != 2 {
		t.Fatalf("page: %d %v", code, b)
	}
	_, b = call(t, "GET", "/api/billing/invoices?status=open", "")
	if len(b["data"].([]any)) != 3 {
		t.Fatalf("status filter: %v", b)
	}
	_, b = call(t, "GET", "/api/billing/invoices?page=9", "")
	if d, ok := b["data"].([]any); !ok || len(d) != 0 {
		t.Fatalf("past the end must be []: %v", b)
	}
	if code, _ = call(t, "GET", "/api/billing/invoices?status=bogus", ""); code != 422 {
		t.Fatalf("bad enum: %d", code)
	}
}

func TestCreate(t *testing.T) {
	ok := `{"customer":"New Co","lines":[{"sku":"SKU-100","qty":2,"unit_cents":500}]}`
	code, b := call(t, "POST", "/api/billing/invoices", ok)
	if code != 201 || b["status"] != "draft" || b["total_cents"].(float64) != 1000 || b["number"] != "INV-0008" {
		t.Fatalf("create: %d %v", code, b)
	}
	code, b = call(t, "POST", "/api/billing/invoices", `{"customer":"x","lines":[]}`)
	errs, _ := b["errors"].(map[string]any)
	if code != 422 || errs["customer"] == nil || errs["lines"] == nil {
		t.Fatalf("422: %d %v", code, b)
	}
	code, b = call(t, "POST", "/api/billing/invoices", `{"customer":"Duplicate Co","lines":[{"sku":"SKU-1","qty":1,"unit_cents":1}]}`)
	if code != 409 || b["code"] != "invoice.duplicate" || b["message"] != "An open invoice for Duplicate Co already exists." {
		t.Fatalf("409: %d %v", code, b)
	}
}
