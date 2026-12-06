package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"summa/internal/db"
	"summa/internal/invoicing"
	"summa/internal/ledger"
)

// invoiceFixture gives each test its own database and two organizations.
type invoiceFixture struct {
	conn         *sql.DB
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
		conn:         conn,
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
	foreignLine, err := f.queries.CreateInvoiceLine(t.Context(), db.CreateInvoiceLineParams{OrganizationID: f.other.ID, InvoiceID: foreignInvoice.ID, Description: "Other line", Quantity: 1, UnitPriceCents: 100})
	if err != nil {
		t.Fatal(err)
	}
	form := url.Values{"customer_id": {strconv.FormatInt(f.customer.ID, 10)}, "number": {"CHANGED"}, "issue_date": {"2026-01-01"}, "due_date": {"2026-01-31"}}
	linePath := path + "/lines/" + strconv.FormatInt(foreignLine.ID, 10)
	for _, tc := range []struct {
		path string
		form url.Values
	}{{path + "/edit", form}, {linePath + "/edit", invoiceLineForm()}, {linePath + "/delete", nil}, {path + "/delete", nil}} {
		if rec := f.post(tc.path, tc.form); rec.Code != http.StatusConflict {
			t.Errorf("foreign action %s: %d %s", tc.path, rec.Code, rec.Body)
		}
	}
}

func TestDraftInvoiceEditingAndDeletion(t *testing.T) {
	f := newInvoiceFixture(t)
	path := f.createDraft(t)
	id, err := strconv.ParseInt(strings.TrimPrefix(path, "/"), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if rec := f.post(path+"/lines", invoiceLineForm()); rec.Code != http.StatusSeeOther {
			t.Fatalf("add line: %d %s", rec.Code, rec.Body)
		}
	}
	lines, err := f.queries.ListInvoiceLines(t.Context(), db.ListInvoiceLinesParams{InvoiceID: id, OrganizationID: f.org.ID})
	if err != nil || len(lines) != 2 {
		t.Fatalf("lines: %+v, %v", lines, err)
	}
	linePath := path + "/lines/" + strconv.FormatInt(lines[0].ID, 10)
	form := url.Values{"customer_id": {strconv.FormatInt(f.customer.ID, 10)}, "number": {"CHANGED"}, "issue_date": {"2026-02-01"}, "due_date": {"2026-02-28"}}
	if rec := f.post(path+"/edit", form); rec.Code != http.StatusSeeOther {
		t.Fatalf("edit invoice: %d %s", rec.Code, rec.Body)
	}
	lineForm := url.Values{"description": {"Changed"}, "quantity": {"3"}, "unit_price": {"2.50"}}
	if rec := f.post(linePath+"/edit", lineForm); rec.Code != http.StatusSeeOther {
		t.Fatalf("edit line: %d %s", rec.Code, rec.Body)
	}
	page := f.get(path)
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "CHANGED") || !strings.Contains(page.Body.String(), "$32.18") || !strings.Contains(page.Body.String(), "Confirm delete draft") {
		t.Fatalf("edited page: %d %s", page.Code, page.Body)
	}
	lineForm.Set("quantity", "9223372036854775807")
	if rec := f.post(linePath+"/edit", lineForm); rec.Code != http.StatusConflict {
		t.Fatalf("overflow edit: %d %s", rec.Code, rec.Body)
	}
	if rec := f.post(linePath+"/delete", nil); rec.Code != http.StatusSeeOther {
		t.Fatalf("remove line: %d %s", rec.Code, rec.Body)
	}
	if rec := f.post(path+"/delete", nil); rec.Code != http.StatusSeeOther {
		t.Fatalf("delete draft: %d %s", rec.Code, rec.Body)
	}
	if rec := f.get(path); rec.Code != http.StatusNotFound {
		t.Fatalf("deleted invoice: %d", rec.Code)
	}
	var count int
	if err := f.conn.QueryRowContext(t.Context(), "SELECT COUNT(*) FROM invoice_lines WHERE invoice_id = ?", id).Scan(&count); err != nil || count != 0 {
		t.Fatalf("remaining lines: %d, %v", count, err)
	}
}

func TestPostedInvoiceRejectsDraftActions(t *testing.T) {
	f := newInvoiceFixture(t)
	path := f.createDraft(t)
	if rec := f.post(path+"/lines", invoiceLineForm()); rec.Code != http.StatusSeeOther {
		t.Fatal(rec.Body)
	}
	id, _ := strconv.ParseInt(strings.TrimPrefix(path, "/"), 10, 64)
	lines, err := f.queries.ListInvoiceLines(t.Context(), db.ListInvoiceLinesParams{InvoiceID: id, OrganizationID: f.org.ID})
	if err != nil || len(lines) != 1 {
		t.Fatalf("lines: %+v, %v", lines, err)
	}
	if rec := f.post(path+"/post", f.accountForm()); rec.Code != http.StatusSeeOther {
		t.Fatalf("post: %d %s", rec.Code, rec.Body)
	}
	form := url.Values{"customer_id": {strconv.FormatInt(f.customer.ID, 10)}, "number": {"CHANGED"}, "issue_date": {"2026-02-01"}, "due_date": {"2026-02-28"}}
	linePath := path + "/lines/" + strconv.FormatInt(lines[0].ID, 10)
	for _, tc := range []struct {
		path string
		form url.Values
	}{{path + "/edit", form}, {linePath + "/edit", invoiceLineForm()}, {linePath + "/delete", nil}, {path + "/delete", nil}} {
		if rec := f.post(tc.path, tc.form); rec.Code != http.StatusConflict {
			t.Errorf("%s: %d %s", tc.path, rec.Code, rec.Body)
		}
	}
	page := f.get(path)
	if page.Code != http.StatusOK || strings.Contains(page.Body.String(), "Confirm delete draft") || strings.Contains(page.Body.String(), "Save invoice") || strings.Contains(page.Body.String(), "Edit or remove line") {
		t.Fatalf("posted page: %d %s", page.Code, page.Body)
	}
	lines, err = f.queries.ListInvoiceLines(t.Context(), db.ListInvoiceLinesParams{InvoiceID: id, OrganizationID: f.org.ID})
	if err != nil || len(lines) != 1 || lines[0].ID == 0 {
		t.Fatalf("posted lines: %+v, %v", lines, err)
	}
}

func TestDraftDeleteCompetesWithPosting(t *testing.T) {
	f := newInvoiceFixture(t)
	path := f.createDraft(t)
	if rec := f.post(path+"/lines", invoiceLineForm()); rec.Code != http.StatusSeeOther {
		t.Fatal(rec.Body)
	}
	id, err := strconv.ParseInt(strings.TrimPrefix(path, "/"), 10, 64)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := f.conn.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	transaction, err := ledger.PostInTx(t.Context(), tx, db.CreateTransactionParams{OrganizationID: f.org.ID, Date: "2026-01-01", Description: "Invoice INV-001"}, []db.CreateEntryParams{
		{AccountID: f.receivable.ID, Direction: "debit", Amount: 2468},
		{AccountID: f.revenue.ID, Direction: "credit", Amount: 2468},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.New(tx).MarkInvoicePosted(t.Context(), db.MarkInvoicePostedParams{OrganizationID: f.org.ID, InvoiceID: id, TransactionID: sql.NullInt64{Int64: transaction.ID, Valid: true}})
	if err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() { result <- invoicing.DeleteDraft(context.Background(), f.conn, f.org.ID, id) }()
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := <-result; !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("delete after concurrent posting: %v", err)
	}
	lines, err := f.queries.ListInvoiceLines(t.Context(), db.ListInvoiceLinesParams{OrganizationID: f.org.ID, InvoiceID: id})
	if err != nil || len(lines) != 1 {
		t.Fatalf("posted lines after concurrent deletion: %+v, %v", lines, err)
	}
}
