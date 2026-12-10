// Package demo creates a fictional Northstar dataset in a new SQLite database.
package demo

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"summa/internal/db"
	"summa/internal/ledger"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

// Create migrates and populates a new database. An existing path is never opened.
func Create(ctx context.Context, path string, today time.Time, migrations fs.FS) (err error) {
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("create new database (existing paths are never changed): %w", err)
	}
	if err = f.Close(); err != nil {
		return err
	}
	defer func() {
		if err != nil {
			_ = os.Remove(path)
		}
	}()
	// The exclusively created file is ours; the application uses the same pragmas.
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	databaseURI := (&url.URL{Scheme: "file", Path: abs}).String()
	conn, err := sql.Open("sqlite", databaseURI+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	if err != nil {
		return err
	}
	defer conn.Close()
	provider, err := goose.NewProvider(goose.DialectSQLite3, conn, migrations)
	if err != nil {
		return err
	}
	if _, err = provider.Up(ctx); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	q := db.New(tx)
	org, err := q.CreateOrganization(ctx, "Northstar Equipment & Supply")
	if err != nil {
		return err
	}
	accounts := make(map[string]int64)
	for _, a := range []struct{ name, kind string }{
		{"Cash", "asset"}, {"Accounts Receivable", "asset"}, {"Inventory", "asset"}, {"Equipment", "asset"},
		{"Accounts Payable", "liability"}, {"Loan Payable", "liability"}, {"Owner Equity", "equity"}, {"Sales Revenue", "revenue"},
		{"Cost of Goods Sold", "expense"}, {"Rent Expense", "expense"}, {"Payroll Expense", "expense"}, {"Utilities Expense", "expense"},
		{"Subscriptions Expense", "expense"}, {"Repairs Expense", "expense"}, {"Insurance Expense", "expense"}, {"Marketing Expense", "expense"},
	} {
		account, e := q.CreateAccount(ctx, db.CreateAccountParams{OrganizationID: org.ID, Name: a.name, Type: a.kind})
		if e != nil {
			return e
		}
		accounts[a.name] = account.ID
	}
	names := []string{"Summit Hospitality", "Canyon Medical", "Evergreen Schools", "Mesa Office Group", "Aspen Hotel Group", "Clearview Clinics", "Cedar Community College", "Redstone Facilities", "Pioneer Office Services", "Willow Care Center", "Silver Creek Lodge", "Westgate Manufacturing"}
	var customers []db.Customer
	for i, name := range names {
		c, e := q.CreateCustomer(ctx, db.CreateCustomerParams{OrganizationID: org.ID, Name: name, Email: sql.NullString{String: fmt.Sprintf("customer%02d@example.com", i+1), Valid: true}})
		if e != nil {
			return e
		}
		customers = append(customers, c)
	}
	post := func(day time.Time, description, debit, credit string, cents int64) (int64, error) {
		t, e := ledger.PostInTx(ctx, tx, db.CreateTransactionParams{OrganizationID: org.ID, Date: day.Format("2006-01-02"), Description: description}, []db.CreateEntryParams{{AccountID: accounts[debit], Direction: "debit", Amount: cents}, {AccountID: accounts[credit], Direction: "credit", Amount: cents}})
		return t.ID, e
	}
	start := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -5, 0)
	for _, item := range []struct {
		description, debit, credit string
		amount                     int64
	}{
		{"Owner investment", "Cash", "Owner Equity", 25000000}, {"Equipment financing", "Cash", "Loan Payable", 8000000}, {"Purchase delivery equipment", "Equipment", "Cash", 4000000}, {"Inventory purchase on credit", "Inventory", "Accounts Payable", 1800000}, {"Payment to inventory supplier", "Accounts Payable", "Cash", 600000},
	} {
		if _, err = post(start, item.description, item.debit, item.credit, item.amount); err != nil {
			return err
		}
	}
	for month := 0; month < 6; month++ {
		anchor := start.AddDate(0, month, 0)
		for slot := 0; slot < 4; slot++ {
			day := anchor.AddDate(0, 0, 2+slot*6)
			if day.After(today) {
				day = today
			}
			c := customers[(month*4+slot)%len(customers)]
			number := fmt.Sprintf("NS-%03d", month*4+slot+1)
			invoice, e := q.CreateInvoice(ctx, db.CreateInvoiceParams{OrganizationID: org.ID, CustomerID: c.ID, Number: number, IssueDate: day.Format("2006-01-02"), DueDate: day.AddDate(0, 0, 30).Format("2006-01-02")})
			if e != nil {
				return e
			}
			price := int64(600000 + month*50000 + slot*90000)
			_, e = q.CreateInvoiceLine(ctx, db.CreateInvoiceLineParams{OrganizationID: org.ID, InvoiceID: invoice.ID, Description: "Commercial equipment and supplies", Quantity: 1, UnitPriceCents: price})
			if e != nil {
				return e
			}
			if month == 5 && slot >= 2 {
				continue
			}
			transactionID, e := post(day, "Invoice "+number, "Accounts Receivable", "Sales Revenue", price)
			if e != nil {
				return e
			}
			_, e = q.MarkInvoicePosted(ctx, db.MarkInvoicePostedParams{TransactionID: sql.NullInt64{Int64: transactionID, Valid: true}, InvoiceID: invoice.ID, OrganizationID: org.ID})
			if e != nil {
				return e
			}
			if slot%2 == 0 {
				if _, e = post(day, "Cost of equipment sold - "+number, "Cost of Goods Sold", "Inventory", price*55/100); e != nil {
					return e
				}
			}
			paid := day.AddDate(0, 0, 18)
			if !paid.After(today) && !(month >= 4 && slot == 1) {
				if _, e = post(paid, "Customer payment - "+c.Name+" ("+number+")", "Cash", "Accounts Receivable", price); e != nil {
					return e
				}
			}
		}
		for _, expense := range []struct {
			day                  int
			description, account string
			amount               int64
		}{{3, "Office lease", "Rent Expense", 275000}, {5, "Monthly payroll", "Payroll Expense", 850000}, {7, "Inventory purchase", "Inventory", 800000}, {9, "Utilities", "Utilities Expense", 72000}, {11, "Equipment maintenance", "Repairs Expense", 42000}, {13, "Cloud software subscription", "Subscriptions Expense", 29900}, {15, "Insurance premium", "Insurance Expense", 61000}, {17, "Local marketing", "Marketing Expense", 45000}, {19, "Second payroll", "Payroll Expense", 850000}} {
			day := anchor.AddDate(0, 0, expense.day-1)
			if !day.After(today) {
				if _, err = post(day, expense.description, expense.account, "Cash", expense.amount+int64(month)*1000); err != nil {
					return err
				}
			}
		}
	}
	for _, item := range []struct {
		days                 int
		description, account string
		amount               int64
	}{{10, "Cloud subscription - possible duplicate A", "Subscriptions Expense", 29900}, {10, "Cloud subscription - possible duplicate B", "Subscriptions Expense", 29900}, {5, "Emergency equipment repair", "Repairs Expense", 1850000}} {
		if _, err = post(today.AddDate(0, 0, -item.days), item.description, item.account, "Cash", item.amount); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Ensure creates the demo once if the path is absent. It builds the database in
// a private temporary directory and publishes it atomically without replacing an
// existing path, including when two processes start at the same time.
func Ensure(ctx context.Context, path string, today time.Time, migrations fs.FS) (bool, error) {
	if _, err := os.Lstat(path); err == nil {
		return false, nil
	} else if !os.IsNotExist(err) {
		return false, err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return false, err
	}
	tempDir, err := os.MkdirTemp(dir, ".northstar-setup-")
	if err != nil {
		return false, err
	}
	defer os.RemoveAll(tempDir)
	tempPath := filepath.Join(tempDir, "northstar.db")
	if err := Create(ctx, tempPath, today, migrations); err != nil {
		return false, err
	}
	if err := os.Link(tempPath, path); err != nil {
		if os.IsExist(err) {
			return false, nil
		}
		return false, fmt.Errorf("publish demo database: %w", err)
	}
	return true, nil
}

// DatabasePath selects an explicitly configured database without seeding it,
// or ensures the separate default demo database exists.
func DatabasePath(ctx context.Context, configuredPath, demoPath string, today time.Time, migrations fs.FS) (string, bool, error) {
	if configuredPath != "" {
		return configuredPath, false, nil
	}
	created, err := Ensure(ctx, demoPath, today, migrations)
	if err != nil {
		return "", false, err
	}
	return demoPath, created, nil
}
