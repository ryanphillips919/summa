package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"summa/internal/db"
	"summa/internal/ledger"
)

func TestDashboardLedgerPeriodsAndOrganizations(t *testing.T) {
	f := newInvoiceFixture(t)
	ctx := t.Context()
	makeAccount := func(name, typ string) db.Account {
		a, e := f.queries.CreateAccount(ctx, db.CreateAccountParams{OrganizationID: f.org.ID, Name: name, Type: typ})
		if e != nil {
			t.Fatal(e)
		}
		return a
	}
	cash := makeAccount("Cash", "asset")
	ar := makeAccount("Accounts Receivable", "asset")
	ap := makeAccount("Accounts Payable", "liability")
	expense := makeAccount("Rent", "expense")
	equity := makeAccount("Equity", "equity")
	post := func(date string, debit, credit db.Account, amount int64) {
		t.Helper()
		_, e := ledger.Post(ctx, f.conn, db.CreateTransactionParams{OrganizationID: f.org.ID, Date: date, Description: date}, []db.CreateEntryParams{{AccountID: debit.ID, Direction: "debit", Amount: amount}, {AccountID: credit.ID, Direction: "credit", Amount: amount}})
		if e != nil {
			t.Fatal(e)
		}
	}
	post("2026-01-01", cash, equity, 100000)
	post("2026-05-20", ar, f.revenue, 70000)
	post("2026-06-01", cash, ar, 20000)
	post("2026-06-02", expense, cash, 15000)
	post("2026-06-03", expense, ap, 10000)
	post("2026-06-04", f.revenue, ar, 5000)
	post("2026-06-20", cash, equity, 999999)
	otherCash, e := f.queries.CreateAccount(ctx, db.CreateAccountParams{OrganizationID: f.other.ID, Name: "Cash", Type: "asset"})
	if e != nil {
		t.Fatal(e)
	}
	_, e = ledger.Post(ctx, f.conn, db.CreateTransactionParams{OrganizationID: f.other.ID, Date: "2026-06-01", Description: "Other"}, []db.CreateEntryParams{{AccountID: otherCash.ID, Direction: "debit", Amount: 500000}, {AccountID: f.otherAccount.ID, Direction: "credit", Amount: 500000}})
	if e != nil {
		t.Fatal(e)
	}
	d, e := (&App{queries: f.queries}).dashboard(ctx, time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC))
	if e != nil {
		t.Fatal(e)
	}
	want := []int64{105000, 45000, 10000, -30000}
	for i, v := range want {
		if d.Metrics[i].Value != v {
			t.Errorf("%s = %d, want %d", d.Metrics[i].Label, d.Metrics[i].Value, v)
		}
	}
	if d.Metrics[0].Trend[4] != 100000 || d.Metrics[3].Trend[4] != 70000 {
		t.Errorf("May trends: cash %v income %v", d.Metrics[0].Trend, d.Metrics[3].Trend)
	}
	if len(d.Flow) != 2 || d.Flow[1].Inflow != 20000 || d.Flow[1].Outflow != 15000 {
		t.Errorf("cash flow: %+v", d.Flow)
	}
}

func TestDashboardEmptyDatabase(t *testing.T) {
	conn, e := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "empty.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close()
	if e = migrate(t.Context(), conn); e != nil {
		t.Fatal(e)
	}
	app := &App{queries: db.New(conn)}
	rec := httptest.NewRecorder()
	app.homepageRoutes().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "No organization yet") {
		t.Fatalf("status %d, body %s", rec.Code, rec.Body.String())
	}
}

func TestNorthstarPages(t *testing.T) {
	path := filepath.Join(t.TempDir(), "northstar.db")
	cmd := exec.Command("go", "run", "./cmd/northstar", "--as-of", time.Now().Format("2006-01-02"), path)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("create demo: %v: %s", err, out)
	}
	conn, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	app := &App{queries: db.New(conn), sqlDB: conn, dbPath: path}
	for _, tc := range []struct {
		name     string
		handler  http.Handler
		path     string
		contains []string
	}{
		{"dashboard", app.homepageRoutes(), "/", []string{"Northstar Equipment &amp; Supply", "Cash position", "Receivables aging", "Unavailable until payments can be allocated", "Last 6 months"}},
		{"invoices", app.invoiceRoutes(), "/", []string{"NS-024", "NS-001", "Draft"}},
		{"customers", app.customerRoutes(), "/", []string{"Summit Hospitality", "Westgate Manufacturing", "customer01@example.com"}},
		{"journal", app.journalRoutes(), "/", []string{"Owner investment", "Accounts Receivable", "Emergency equipment repair"}},
		{"analytics page", app.analyticsRoutes(), "/", []string{"Analytics"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			tc.handler.ServeHTTP(rec, httptest.NewRequest("GET", tc.path, nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
			}
			for _, text := range tc.contains {
				if !strings.Contains(rec.Body.String(), text) {
					t.Errorf("missing %q", text)
				}
			}
		})
	}
	if python := os.Getenv("SUMMA_ANALYTICS_PYTHON"); python != "" {
		t.Run("analytics API", func(t *testing.T) {
			rec := httptest.NewRecorder()
			app.analyticsAPIRoutes().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
			}
			var result struct {
				SourceTransactionID int64 `json:"source_transaction_id"`
				Summary             struct {
					MovementCount int `json:"movement_count"`
				} `json:"summary"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &result); err != nil || result.SourceTransactionID == 0 || result.Summary.MovementCount == 0 {
				t.Fatalf("invalid analytics: %+v %v", result, err)
			}
		})
	}
}
