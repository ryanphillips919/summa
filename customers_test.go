package main

import (
	"database/sql"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"summa/internal/db"

	"github.com/pressly/goose/v3"
)

func TestCustomersPage(t *testing.T) {
	f := newInvoiceFixture(t)
	_, err := f.queries.CreateCustomer(t.Context(), db.CreateCustomerParams{OrganizationID: f.other.ID, Name: "Other organization customer"})
	if err != nil {
		t.Fatal(err)
	}
	app := &App{queries: f.queries}
	rec := httptest.NewRecorder()
	app.customerRoutes().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, expected := range []string{"Acme", "href=\"/invoices/\"", "href=\"/customers/\""} {
		if !strings.Contains(body, expected) {
			t.Errorf("missing %q", expected)
		}
	}
	if strings.Contains(body, "Other organization customer") {
		t.Error("showed another organization's customer")
	}
}

func TestCustomerDetailsAndOrganizationScope(t *testing.T) {
	f := newInvoiceFixture(t)
	other, err := f.queries.CreateCustomer(t.Context(), db.CreateCustomerParams{OrganizationID: f.other.ID, Name: "Other customer"})
	if err != nil {
		t.Fatal(err)
	}
	app := &App{queries: f.queries}
	router := app.customerRoutes()
	form := url.Values{"name": {"Northstar Client"}, "email": {"billing@example.com"}, "phone": {"555-0101"}, "contact_person": {"Morgan"}, "notes": {"Call before delivery"}}
	post := func(path string, form url.Values) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	if rec := post("/", form); rec.Code != http.StatusSeeOther {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	customers, err := f.queries.ListCustomers(t.Context(), f.org.ID)
	if err != nil || len(customers) != 2 {
		t.Fatalf("customers: %+v, %v", customers, err)
	}
	customer := customers[1]
	if customer.Name != "Northstar Client" || customer.Email.String != "billing@example.com" || customer.Phone.String != "555-0101" || customer.ContactPerson.String != "Morgan" || customer.Notes.String != "Call before delivery" {
		t.Fatalf("created: %+v", customer)
	}
	path := fmt.Sprintf("/%d", customer.ID)
	form.Set("phone", "555-0102")
	form.Set("notes", "Email first")
	if rec := post(path, form); rec.Code != http.StatusSeeOther {
		t.Fatalf("update: %d %s", rec.Code, rec.Body)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest("GET", path+"/edit", nil))
	for _, want := range []string{"555-0102", "Morgan", "Email first"} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("edit page missing %q", want)
		}
	}
	form.Set("name", "")
	if rec = post(path, form); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Email first") {
		t.Fatalf("validation: %d %s", rec.Code, rec.Body)
	}
	form.Set("name", "Should not save")
	foreignPath := fmt.Sprintf("/%d", other.ID)
	if rec = post(foreignPath, form); rec.Code != http.StatusNotFound {
		t.Fatalf("foreign update: %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest("GET", foreignPath+"/edit", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("foreign edit: %d", rec.Code)
	}
	unchanged, err := f.queries.GetCustomer(t.Context(), db.GetCustomerParams{OrganizationID: f.other.ID, CustomerID: other.ID})
	if err != nil || unchanged.Name != "Other customer" {
		t.Fatalf("foreign customer changed: %+v %v", unchanged, err)
	}
}

func TestCustomerMigrationPreservesExistingData(t *testing.T) {
	conn, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "migration.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	files, err := fs.Sub(migrations, "internal/db/migrations")
	if err != nil {
		t.Fatal(err)
	}
	provider, err := goose.NewProvider(goose.DialectSQLite3, conn, files)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = provider.UpTo(t.Context(), 9); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{`INSERT INTO organizations (id,name) VALUES (1,'Existing')`, `INSERT INTO customers (id,organization_id,name,email) VALUES (1,1,'Existing customer','old@example.com')`, `INSERT INTO invoices (organization_id,customer_id,number,issue_date,due_date) VALUES (1,1,'OLD-1','2026-01-01','2026-01-31')`} {
		if _, err = conn.ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	if err = migrate(t.Context(), conn); err != nil {
		t.Fatal(err)
	}
	customer, err := db.New(conn).GetCustomer(t.Context(), db.GetCustomerParams{OrganizationID: 1, CustomerID: 1})
	if err != nil || customer.Name != "Existing customer" || customer.Email.String != "old@example.com" || customer.Phone.Valid {
		t.Fatalf("customer after migration: %+v %v", customer, err)
	}
	var count int
	if err = conn.QueryRow(`SELECT count(*) FROM invoices WHERE customer_id=1`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("invoice after migration: %d %v", count, err)
	}
}
