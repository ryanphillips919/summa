package main

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"summa/internal/db"
)

func TestCustomerDetailsForm(t *testing.T) {
	conn, err := openDatabase(t.Context(), filepath.Join(t.TempDir(), "customers.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	queries := db.New(conn)
	org, err := queries.CreateOrganization(t.Context(), "Organization")
	if err != nil {
		t.Fatal(err)
	}
	server, nc, err := startEmbeddedNATS(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	defer shutdownEmbeddedNATS(nc, server)
	kv, err := StartKV(nc)
	if err != nil {
		t.Fatal(err)
	}
	app := &App{queries: queries, orgID: org.ID, kv: kv}
	router := app.customerRoutes()
	post := func(path string, form url.Values) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	form := url.Values{"name": {"Acme"}, "email": {"billing@example.com"}, "phone": {"555-0101"}, "contact_person": {"Alex"}, "notes": {"Email invoices"}}
	if rec := post("/", form); rec.Code != http.StatusSeeOther {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	customers, err := queries.ListCustomers(t.Context(), org.ID)
	if err != nil || len(customers) != 1 {
		t.Fatalf("customers: %v, %v", customers, err)
	}
	customer := customers[0]
	path := "/" + strconv.FormatInt(customer.ID, 10)
	if customer.Phone.String != "555-0101" || customer.ContactPerson.String != "Alex" || customer.Notes.String != "Email invoices" {
		t.Fatalf("created customer: %+v", customer)
	}
	form.Set("phone", "555-0102")
	form.Set("contact_person", "Morgan")
	form.Set("notes", "Call first")
	if rec := post(path, form); rec.Code != http.StatusSeeOther {
		t.Fatalf("update: %d %s", rec.Code, rec.Body.String())
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	for _, value := range []string{"555-0102", "Morgan", "Call first"} {
		if !strings.Contains(rec.Body.String(), value) {
			t.Errorf("customer list missing %q", value)
		}
	}
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path+"/edit", nil))
	for _, value := range []string{"555-0102", "Morgan", "Call first"} {
		if !strings.Contains(rec.Body.String(), value) {
			t.Errorf("edit form missing %q", value)
		}
	}
	if _, err := kv.Get(context.Background(), "customers.update"); err != nil {
		t.Fatalf("live update notification: %v", err)
	}
	form.Set("name", "")
	rec = post(path, form)
	for _, value := range []string{"Name is required.", "555-0102", "Morgan", "Call first"} {
		if !strings.Contains(rec.Body.String(), value) {
			t.Errorf("validation response missing %q", value)
		}
	}
}

type customerStreamWriter struct {
	header http.Header
	writer *io.PipeWriter
}

func (w *customerStreamWriter) Header() http.Header         { return w.header }
func (w *customerStreamWriter) WriteHeader(int)             {}
func (w *customerStreamWriter) Write(p []byte) (int, error) { return w.writer.Write(p) }
func (w *customerStreamWriter) Flush()                      {}

func TestCustomerSaveWithLiveWatcher(t *testing.T) {
	conn, err := openDatabase(t.Context(), filepath.Join(t.TempDir(), "customers.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	queries := db.New(conn)
	org, err := queries.CreateOrganization(t.Context(), "Organization")
	if err != nil {
		t.Fatal(err)
	}
	ns, nc, err := startEmbeddedNATS(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	defer shutdownEmbeddedNATS(nc, ns)
	kv, err := StartKV(nc)
	if err != nil {
		t.Fatal(err)
	}
	app := &App{queries: queries, orgID: org.ID, kv: kv}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	pipeReader, pipeWriter := io.Pipe()
	defer pipeReader.Close()
	defer pipeWriter.Close()
	stream := &customerStreamWriter{header: make(http.Header), writer: pipeWriter}
	go func() {
		defer pipeWriter.Close()
		app.customerWatchHandler(stream, httptest.NewRequest(http.MethodGet, "/customers/watch", nil).WithContext(ctx))
	}()
	reader := bufio.NewReader(pipeReader)
	if _, err := reader.ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	if _, err := reader.ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	form := url.Values{"name": {"Acme"}, "notes": {"Live update"}}
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(form.Encode())).WithContext(ctx)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	app.customerRoutes().ServeHTTP(response, req)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("save with watcher connected: %d %s", response.Code, response.Body.String())
	}
	line, err := reader.ReadString('\n')
	if err != nil || !strings.Contains(line, "Live update") {
		t.Fatalf("live update: %q, %v", line, err)
	}
}
