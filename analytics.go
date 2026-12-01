package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"summa/internal/analytics"
	"summa/internal/db"
	"summa/views"

	"github.com/go-chi/chi/v5"
)

func (app *App) analyticsRoutes() chi.Router {
	r := chi.NewRouter()

	r.Get("/", app.analyticsPageHandler)
	r.Handle(
		"/*",
		http.StripPrefix(
			"/analytics/",
			http.FileServer(http.Dir("analytics/web")),
		),
	)

	return r
}

func (app *App) analyticsPageHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	if err := views.AnalyticsPage().Render(r.Context(), w); err != nil {
		http.Error(
			w,
			"could not render analytics page",
			http.StatusInternalServerError,
		)
	}
}

func (app *App) analyticsHandler(
	w http.ResponseWriter,
	r *http.Request,
) {
	currentTransactionID, err := app.queries.LatestTransactionID(
		r.Context(),
		app.orgID,
	)
	if err != nil {
		log.Printf("read latest ledger transaction: %v", err)
		writeJSONError(
			w,
			http.StatusInternalServerError,
			"analytics could not load",
		)
		return
	}

	run, err := app.queries.GetAnalyticsRun(r.Context(), app.orgID)
	if errors.Is(err, sql.ErrNoRows) ||
		(err == nil && currentTransactionID > run.SourceTransactionID) {
		result, runErr := analytics.RunDatabase(
			r.Context(),
			app.databasePath,
			app.orgID,
			30,
			120,
		)
		if errors.Is(runErr, analytics.ErrNoCashMovements) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if runErr != nil {
			log.Printf("run analytics: %v", runErr)
			writeJSONError(
				w,
				http.StatusInternalServerError,
				"analytics could not run",
			)
			return
		}

		var analysis struct {
			SourceTransactionID int64 `json:"source_transaction_id"`
			ForecastDays        int64 `json:"forecast_days"`
			ObservationDays     int64 `json:"observation_days"`
			Summary             struct {
				ForecastModel string `json:"forecast_model"`
			} `json:"summary"`
		}
		if err := json.Unmarshal(result, &analysis); err != nil {
			log.Printf("decode analytics result: %v", err)
			writeJSONError(
				w,
				http.StatusInternalServerError,
				"analytics returned an invalid result",
			)
			return
		}

		run, err = app.queries.UpsertAnalyticsRun(
			r.Context(),
			db.UpsertAnalyticsRunParams{
				OrganizationID:      app.orgID,
				SourceTransactionID: analysis.SourceTransactionID,
				ForecastDays:        analysis.ForecastDays,
				ObservationDays:     analysis.ObservationDays,
				Model:               analysis.Summary.ForecastModel,
				ResultJson:          string(result),
			},
		)
	}
	if err != nil {
		log.Printf("read analytics run: %v", err)
		writeJSONError(
			w,
			http.StatusInternalServerError,
			"analytics could not load",
		)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(run.ResultJson))
}
