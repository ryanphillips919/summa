package main

import (
	"encoding/json"
	"net/http"
	"net/url"

	"summa/internal/db"

	"github.com/go-chi/chi/v5"
)

func (a *App) reviewRoutes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", a.reviewStatesHandler)
	r.Put("/{signalKey}", a.markSignalReviewedHandler)
	r.Delete("/{signalKey}", a.clearSignalReviewHandler)
	return r
}

func (a *App) reviewStatesHandler(w http.ResponseWriter, r *http.Request) {
	keys, err := a.queries.ListReviewedSignalKeys(r.Context(), analyticsOrgID)
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "review states could not load")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string][]string{
		"reviewed_signal_keys": keys,
	})
}

func (a *App) markSignalReviewedHandler(w http.ResponseWriter, r *http.Request) {
	signalKey, err := url.PathUnescape(chi.URLParam(r, "signalKey"))
	if err != nil || signalKey == "" {
		writeJSONError(w, http.StatusBadRequest, "review signal is required")
		return
	}

	if err := a.queries.MarkSignalReviewed(r.Context(), db.MarkSignalReviewedParams{
		OrganizationID: analyticsOrgID,
		SignalKey:      signalKey,
	}); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "review state could not save")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (a *App) clearSignalReviewHandler(w http.ResponseWriter, r *http.Request) {
	signalKey, err := url.PathUnescape(chi.URLParam(r, "signalKey"))
	if err != nil || signalKey == "" {
		writeJSONError(w, http.StatusBadRequest, "review signal is required")
		return
	}

	if err := a.queries.ClearSignalReview(r.Context(), db.ClearSignalReviewParams{
		OrganizationID: analyticsOrgID,
		SignalKey:      signalKey,
	}); err != nil {
		writeJSONError(w, http.StatusInternalServerError, "review state could not save")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
