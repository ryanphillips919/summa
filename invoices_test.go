package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"summa/internal/db"
)

// invoiceFixture gives each test its own database and two organizations.
type invoiceFixture struct {
	queries      *db.Queries
	router       http.Handler
	org          db.Organization
	other        db.Organization
	customer     db.Customer
	receivable   db.Account
	revenue      db.Account
	otherAccount db.Account
}

func newInvoiceFixture(t *testing.T) invoiceFixture {
	t.Helper()

	conn, err := openDatabase(t.Context(), filepath.Join(t.TempDir(), "invoices.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	q := db.New(conn)
	org, err := q.CreateOrganization(t.Context(), "Organization")
	if err != nil {
		t.Fatal(err)
	}
	other, err := q.CreateOrganization(t.Context(), "Other")
	if err != nil {
		t.Fatal(err)
	}
	customer, err := q.CreateCustomer(t.Context(), db.CreateCustomerParams{OrganizationID: org.ID, Name: "Acme"})
	if err != nil {
		t.Fatal(err)
	}
	receivable, err := q.CreateAccount(t.Context(), db.CreateAccountParams{OrganizationID: org.ID, Name: "Receivable", Type: "asset"})
	if err != nil {
		t.Fatal(err)
	}
	revenue, err := q.CreateAccount(t.Context(), db.CreateAccountParams{OrganizationID: org.ID, Name: "Sales", Type: "revenue"})
	if err != nil {
		t.Fatal(err)
	}
	otherAccount, err := q.CreateAccount(t.Context(), db.CreateAccountParams{OrganizationID: other.ID, Name: "Other asset", Type: "asset"})
	if err != nil {
		t.Fatal(err)
	}
	return invoiceFixture{
		queries:      q,
		router:       (&App{queries: q, sqlDB: conn, orgID: org.ID}).invoiceRoutes(),
		org:          org,
		other:        other,
		customer:     customer,
		receivable:   receivable,
		revenue:      revenue,
		otherAccount: otherAccount,
	}
}

func (f invoiceFixture) post(path string, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	f.router.ServeHTTP(rec, req)
	return rec
}

func (f invoiceFixture) get(path string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	f.router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func (f invoiceFixture) createDraft(t *testing.T) string {
	t.Helper()
	rec := f.post("/", url.Values{
		"customer_id": {strconv.FormatInt(f.customer.ID, 10)},
		"number":      {"INV-001"},
		"issue_date":  {"2026-01-01"},
		"due_date":    {"2026-01-31"},
	})
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	path := strings.TrimPrefix(rec.Header().Get("Location"), "/invoices")
	if path == "" || path == "/" {
		t.Fatalf("unexpected redirect %q", rec.Header().Get("Location"))
	}
	return path
}

func (f invoiceFixture) accountForm() url.Values {
	return url.Values{
		"receivable_account_id": {strconv.FormatInt(f.receivable.ID, 10)},
		"revenue_account_id":    {strconv.FormatInt(f.revenue.ID, 10)},
	}
}

func invoiceLineForm() url.Values {
	return url.Values{"description": {"Equipment"}, "quantity": {"2"}, "unit_price": {"12.34"}}
}

// TestInvoiceDraftAndLineItems checks draft totals and line-item validation.
func TestInvoiceDraftAndLineItems(t *testing.T) {
	f := newInvoiceFixture(t)
	path := f.createDraft(t)

	if rec := f.get(path); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Acme") || !strings.Contains(rec.Body.String(), "$0.00") {
		t.Fatalf("empty invoice details: %d %s", rec.Code, rec.Body.String())
	}
	if rec := f.post(path+"/post", f.accountForm()); rec.Code != http.StatusBadRequest {
		t.Fatalf("empty invoice post: %d", rec.Code)
	}
	line := invoiceLineForm()
	if rec := f.post(path+"/lines", line); rec.Code != http.StatusSeeOther {
		t.Fatalf("add line: %d %s", rec.Code, rec.Body.String())
	}
	for _, price := range []string{"-1", "1.234", "1e2", "92233720368547758.08"} {
		line.Set("unit_price", price)
		if rec := f.post(path+"/lines", line); rec.Code != http.StatusBadRequest {
			t.Errorf("price %q: got %d", price, rec.Code)
		}
	}
	// A valid individual price can still overflow the existing invoice total.
	line.Set("unit_price", "92233720368547758.07")
	line.Set("quantity", "1")
	if rec := f.post(path+"/lines", line); rec.Code != http.StatusConflict {
		t.Fatalf("overflowing total: %d", rec.Code)
	}
	for _, page := range []string{path, "/"} {
		rec := f.get(page)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "$24.68") {
			t.Fatalf("GET %s: %d %s", page, rec.Code, rec.Body.String())
		}
	}
}

// TestInvoicePosting checks the ledger entries and locks on a posted invoice.
func TestInvoicePosting(t *testing.T) {
	f := newInvoiceFixture(t)
	path := f.createDraft(t)
	if rec := f.post(path+"/lines", invoiceLineForm()); rec.Code != http.StatusSeeOther {
		t.Fatalf("add line: %d %s", rec.Code, rec.Body.String())
	}
	accounts := f.accountForm()
	accounts.Set("receivable_account_id", strconv.FormatInt(f.otherAccount.ID, 10))
	if rec := f.post(path+"/post", accounts); rec.Code != http.StatusBadRequest {
		t.Fatalf("foreign account: %d", rec.Code)
	}
	accounts.Set("receivable_account_id", strconv.FormatInt(f.receivable.ID, 10))
	if rec := f.post(path+"/post", accounts); rec.Code != http.StatusSeeOther {
		t.Fatalf("post: %d %s", rec.Code, rec.Body.String())
	}
	if rec := f.post(path+"/post", accounts); rec.Code != http.StatusBadRequest {
		t.Fatalf("post twice: %d", rec.Code)
	}
	line := invoiceLineForm()
	line.Set("unit_price", "1.00")
	line.Set("quantity", "1")
	if rec := f.post(path+"/lines", line); rec.Code != http.StatusConflict {
		t.Fatalf("add to posted invoice: %d", rec.Code)
	}
	rec := f.get(path)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Posted") || strings.Contains(rec.Body.String(), "Add line item") || strings.Contains(rec.Body.String(), "Post invoice</button>") {
		t.Fatalf("posted page: %d %s", rec.Code, rec.Body.String())
	}
	invoices, err := f.queries.ListInvoices(t.Context(), f.org.ID)
	if err != nil || len(invoices) != 1 || !invoices[0].PostedTransactionID.Valid {
		t.Fatalf("posted invoice: %+v, %v", invoices, err)
	}
	entries, err := f.queries.ListEntries(t.Context(), invoices[0].PostedTransactionID.Int64)
	if err != nil || len(entries) != 2 ||
		entries[0].AccountID != f.receivable.ID || entries[0].Direction != "debit" || entries[0].Amount != 2468 ||
		entries[1].AccountID != f.revenue.ID || entries[1].Direction != "credit" || entries[1].Amount != 2468 {
		t.Fatalf("ledger entries: %+v, %v", entries, err)
	}
}

// TestInvoiceOrganizationIsolation checks that another organization's invoice is inaccessible.
func TestInvoiceOrganizationIsolation(t *testing.T) {
	f := newInvoiceFixture(t)
	foreignCustomer, err := f.queries.CreateCustomer(t.Context(), db.CreateCustomerParams{OrganizationID: f.other.ID, Name: "Other customer"})
	if err != nil {
		t.Fatal(err)
	}
	foreignInvoice, err := f.queries.CreateInvoice(t.Context(), db.CreateInvoiceParams{OrganizationID: f.other.ID, CustomerID: foreignCustomer.ID, Number: "OTHER", IssueDate: "2026-01-01", DueDate: "2026-01-31"})
	if err != nil {
		t.Fatal(err)
	}
	path := "/" + strconv.FormatInt(foreignInvoice.ID, 10)
	if rec := f.get(path); rec.Code != http.StatusNotFound {
		t.Fatalf("foreign invoice: %d", rec.Code)
	}
	if rec := f.post(path+"/lines", invoiceLineForm()); rec.Code != http.StatusConflict {
		t.Fatalf("foreign line: %d", rec.Code)
	}
	if rec := f.post(path+"/post", f.accountForm()); rec.Code != http.StatusBadRequest {
		t.Fatalf("post foreign invoice: %d", rec.Code)
	}
}
