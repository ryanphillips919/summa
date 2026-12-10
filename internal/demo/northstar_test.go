package demo

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"testing/fstest"
	"time"
)

func demoMigrations(t *testing.T) string {
	t.Helper()
	path, err := filepath.Abs("../db/migrations")
	if err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDefaultDatabaseIsSeededOnce(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data", "northstar.db")
	migrations := os.DirFS(demoMigrations(t))
	date := time.Date(2026, 12, 9, 19, 0, 0, 0, time.FixedZone("MST", -7*60*60))
	selected, created, err := DatabasePath(t.Context(), "", path, date, migrations)
	if err != nil || !created || selected != path {
		t.Fatalf("first startup: %q %v %v", selected, created, err)
	}
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var count int
	if err = conn.QueryRow(`SELECT count(*) FROM customers`).Scan(&count); err != nil || count != 12 {
		t.Fatalf("seed customers: %d %v", count, err)
	}
	if err = conn.QueryRow(`SELECT count(*) FROM transactions WHERE date > '2026-12-09'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("future transactions: %d %v", count, err)
	}
	if _, err = conn.Exec(`INSERT INTO customers (organization_id,name) VALUES (1,'Demo day change')`); err != nil {
		t.Fatal(err)
	}
	selected, created, err = DatabasePath(t.Context(), "", path, date, migrations)
	if err != nil || created || selected != path {
		t.Fatalf("second startup: %q %v %v", selected, created, err)
	}
	if err = conn.QueryRow(`SELECT count(*) FROM customers WHERE name='Demo day change'`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("change not preserved: %d %v", count, err)
	}
	if err = conn.QueryRow(`SELECT count(*) FROM invoices`).Scan(&count); err != nil || count != 24 {
		t.Fatalf("invoices duplicated: %d %v", count, err)
	}
}

func TestDatabasePathPreservesExistingAndConfiguredPaths(t *testing.T) {
	dir := t.TempDir()
	defaultPath := filepath.Join(dir, "demo.db")
	explicitPath := filepath.Join(dir, "other.db")
	migrations := os.DirFS(demoMigrations(t))
	if err := os.WriteFile(explicitPath, []byte("preserve existing data"), 0600); err != nil {
		t.Fatal(err)
	}
	selected, created, err := DatabasePath(t.Context(), explicitPath, defaultPath, time.Now(), migrations)
	if err != nil || created || selected != explicitPath {
		t.Fatalf("explicit: %q %v %v", selected, created, err)
	}
	if _, err = os.Stat(defaultPath); !os.IsNotExist(err) {
		t.Fatalf("created default with override: %v", err)
	}
	if data, err := os.ReadFile(explicitPath); err != nil || string(data) != "preserve existing data" {
		t.Fatalf("explicit data changed: %q %v", data, err)
	}
	if err = os.WriteFile(defaultPath, []byte("existing demo path"), 0600); err != nil {
		t.Fatal(err)
	}
	selected, created, err = DatabasePath(t.Context(), "", defaultPath, time.Now(), migrations)
	if err != nil || created || selected != defaultPath {
		t.Fatalf("existing: %q %v %v", selected, created, err)
	}
	if data, err := os.ReadFile(defaultPath); err != nil || string(data) != "existing demo path" {
		t.Fatalf("existing data changed: %q %v", data, err)
	}
}

func TestConcurrentStartupPublishesOnlyOneDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "northstar.db")
	migrations := os.DirFS(demoMigrations(t))
	date := time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
	var group sync.WaitGroup
	var mu sync.Mutex
	var errors []error
	createdCount := 0
	for range 3 {
		group.Add(1)
		go func() {
			defer group.Done()
			created, err := Ensure(context.Background(), path, date, migrations)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				errors = append(errors, err)
			}
			if created {
				createdCount++
			}
		}()
	}
	group.Wait()
	if len(errors) > 0 || createdCount != 1 {
		t.Fatalf("created %d times, errors: %v", createdCount, errors)
	}
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var count int
	if err = conn.QueryRow(`SELECT count(*) FROM invoices`).Scan(&count); err != nil || count != 24 {
		t.Fatalf("database incomplete: %d %v", count, err)
	}
}

func TestFailedSetupDoesNotPublishDatabase(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "northstar.db")
	if _, err := Ensure(t.Context(), path, time.Now(), fstest.MapFS{}); err == nil {
		t.Fatal("expected migration failure")
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 0 {
		t.Fatalf("setup left files: %v %v", entries, err)
	}
}
