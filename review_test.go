package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"testing"

	"summa/internal/db"

	"github.com/go-chi/chi/v5"
	_ "modernc.org/sqlite"
)

func TestReviewStatusPersistsAndCanBeUndone(t *testing.T) {
	// Use a fresh, temporary database. This runs the same migrations as the
	// application and never touches data/northstar.db.
	databasePath := filepath.Join(t.TempDir(), "reviews.db")
	conn, err := sql.Open("sqlite", databasePath)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })

	if err := migrate(t.Context(), conn); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}

	queries := db.New(conn)

	firstOrg, err := queries.CreateOrganization(t.Context(), "First organization")
	if err != nil {
		t.Fatalf("create first organization: %v", err)
	}
	secondOrg, err := queries.CreateOrganization(t.Context(), "Second organization")
	if err != nil {
		t.Fatalf("create second organization: %v", err)
	}

	// The review routes currently use analyticsOrgID as their demo scope.
	if firstOrg.ID != int64(analyticsOrgID) {
		t.Fatalf("first organization ID = %d; expected demo organization %d",
			firstOrg.ID, analyticsOrgID)
	}

	app := &App{sqlDB: conn, queries: queries}
	router := chi.NewRouter()
	router.Mount("/api/reviews", app.reviewRoutes())

	request := func(method, path string) *httptest.ResponseRecorder {
		t.Helper()
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, nil)
		router.ServeHTTP(recorder, req)
		return recorder
	}

	getReviewed := func() []string {
		t.Helper()
		response := request(http.MethodGet, "/api/reviews")
		if response.Code != http.StatusOK {
			t.Fatalf("GET reviews: status %d, body %s",
				response.Code, response.Body.String())
		}

		var result struct {
			ReviewedSignalKeys []string `json:"reviewed_signal_keys"`
		}
		if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
			t.Fatalf("decode reviews: %v", err)
		}
		return result.ReviewedSignalKeys
	}

	// The comma exercises a grouped duplicate signal, and the colon exercises
	// the URL encoding that previously caused status to disappear on refresh.
	signalKey := "potential_duplicate:97,98"
	signalPath := "/api/reviews/" + url.PathEscape(signalKey)

	// A second organization can have the same signal key independently.
	err = queries.MarkSignalReviewed(t.Context(), db.MarkSignalReviewedParams{
		OrganizationID: secondOrg.ID,
		SignalKey:      signalKey,
	})
	if err != nil {
		t.Fatalf("mark second organization's signal reviewed: %v", err)
	}

	if keys := getReviewed(); slices.Contains(keys, signalKey) {
		t.Fatalf("first organization unexpectedly sees second organization's review: %v", keys)
	}

	response := request(http.MethodPut, signalPath)
	if response.Code != http.StatusNoContent {
		t.Fatalf("mark reviewed: status %d, body %s",
			response.Code, response.Body.String())
	}

	// A separate GET models what happens after the page reloads.
	if keys := getReviewed(); !slices.Contains(keys, signalKey) {
		t.Fatalf("reviewed key missing after reload: got %v, want %q", keys, signalKey)
	}

	response = request(http.MethodDelete, signalPath)
	if response.Code != http.StatusNoContent {
		t.Fatalf("undo review: status %d, body %s",
			response.Code, response.Body.String())
	}

	if keys := getReviewed(); slices.Contains(keys, signalKey) {
		t.Fatalf("key still reviewed after undo: %v", keys)
	}

	secondKeys, err := queries.ListReviewedSignalKeys(t.Context(), secondOrg.ID)
	if err != nil {
		t.Fatalf("list second organization's reviews: %v", err)
	}
	if !slices.Contains(secondKeys, signalKey) {
		t.Fatalf("undo removed another organization's review: %v", secondKeys)
	}
}
