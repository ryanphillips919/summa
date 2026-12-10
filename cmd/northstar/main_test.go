package main

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"summa/internal/demo"
)

func TestCreateDemoAndRefuseExistingPaths(t *testing.T) {
	t.Chdir("../..")
	path := filepath.Join(t.TempDir(), "northstar.db")
	date := time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
	if err := demo.Create(context.Background(), path, date, os.DirFS("internal/db/migrations")); err != nil {
		t.Fatal(err)
	}
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	for query, want := range map[string]int{"SELECT count(*) FROM customers": 12, "SELECT count(*) FROM invoices": 24, "SELECT count(*) FROM invoices WHERE posted_transaction_id IS NULL": 2, "SELECT count(*) FROM transactions": 109, "SELECT count(*) FROM (SELECT t.id FROM transactions t LEFT JOIN entries e ON e.transaction_id=t.id GROUP BY t.id HAVING count(e.id)<2 OR sum(CASE e.direction WHEN 'debit' THEN e.amount ELSE -e.amount END)!=0)": 0, "SELECT count(*) FROM pragma_foreign_key_check": 0,
		`SELECT count(*) FROM invoices i WHERE i.posted_transaction_id IS NOT NULL AND (
           SELECT coalesce(sum(CASE WHEN e.direction = 'debit' AND a.name = 'Accounts Receivable' THEN e.amount ELSE 0 END), 0)
           FROM entries e JOIN accounts a ON a.id = e.account_id WHERE e.transaction_id = i.posted_transaction_id
         ) != (SELECT coalesce(sum(quantity * unit_price_cents), 0) FROM invoice_lines WHERE invoice_id = i.id)`: 0} {
		var got int
		if err = conn.QueryRow(query).Scan(&got); err != nil || got != want {
			t.Errorf("%s = %d, %v; want %d", query, got, err, want)
		}
	}
	secondPath := filepath.Join(t.TempDir(), "second.db")
	if err := demo.Create(context.Background(), secondPath, date, os.DirFS("internal/db/migrations")); err != nil {
		t.Fatal(err)
	}
	second, err := sql.Open("sqlite", secondPath)
	if err != nil {
		t.Fatal(err)
	}
	defer second.Close()
	for _, table := range []string{"organizations", "accounts", "customers", "invoices", "invoice_lines", "transactions", "entries"} {
		readRows := func(c *sql.DB) []string {
			rows, err := c.Query("SELECT * FROM " + table + " ORDER BY id")
			if err != nil {
				t.Fatal(err)
			}
			defer rows.Close()
			columns, err := rows.Columns()
			if err != nil {
				t.Fatal(err)
			}
			var result []string
			for rows.Next() {
				values := make([]any, len(columns))
				pointers := make([]any, len(columns))
				for i := range values {
					pointers[i] = &values[i]
				}
				if err := rows.Scan(pointers...); err != nil {
					t.Fatal(err)
				}
				result = append(result, fmt.Sprint(values))
			}
			if err := rows.Err(); err != nil {
				t.Fatal(err)
			}
			return result
		}
		if !reflect.DeepEqual(readRows(conn), readRows(second)) {
			t.Errorf("%s differs between runs", table)
		}
	}
	conn.Close()
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = demo.Create(context.Background(), path, date, os.DirFS("internal/db/migrations")); err == nil {
		t.Fatal("existing database accepted")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("existing database changed")
	}
	existing := filepath.Join(t.TempDir(), "existing.db")
	if err = os.WriteFile(existing, []byte("preserve me"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = demo.Create(context.Background(), existing, date, os.DirFS("internal/db/migrations")); err == nil {
		t.Fatal("existing file accepted")
	}
	data, _ := os.ReadFile(existing)
	if string(data) != "preserve me" {
		t.Fatal("existing file changed")
	}
}
