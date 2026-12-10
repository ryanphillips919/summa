package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"summa/internal/db"
	"summa/internal/ledger"
	"summa/views"
)

func (a *App) homepageRoutes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", a.homepageHandler)
	return r
}

func (a *App) homepageHandler(w http.ResponseWriter, r *http.Request) {
	d, err := a.dashboard(r.Context(), time.Now())
	if err != nil {
		log.Printf("load dashboard: %v", err)
		http.Error(w, "Could not load dashboard", http.StatusInternalServerError)
		return
	}
	if err := views.HomePage(d).Render(r.Context(), w); err != nil {
		log.Printf("render dashboard: %v", err)
	}
}

func (a *App) dashboard(ctx context.Context, today time.Time) (views.DashboardData, error) {
	d := views.DashboardData{Period: today.Format("Jan 2, 2006")}
	org, err := a.queries.GetOrganization(ctx, journalOrganizationID)
	if errors.Is(err, sql.ErrNoRows) {
		return d, nil
	}
	if err != nil {
		return d, err
	}
	d.Organization = org.Name
	d.Metrics = []views.DashboardMetric{{Key: "cash", Label: "Cash position"}, {Key: "receivables", Label: "Accounts receivable"}, {Key: "payables", Label: "Accounts payable"}, {Key: "net-income", Label: "Net income"}}
	month := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, today.Location())
	for i := -5; i <= 0; i++ {
		start := month.AddDate(0, i, 0)
		end := start.AddDate(0, 1, -1)
		if end.After(today) {
			end = today
		}
		endDate := end.Format("2006-01-02")
		balances, err := a.queries.DashboardAccountTotals(ctx, db.DashboardAccountTotalsParams{OrgID: journalOrganizationID, StartDate: "0000-01-01", EndDate: endDate})
		if err != nil {
			return d, err
		}
		income, err := a.queries.DashboardAccountTotals(ctx, db.DashboardAccountTotalsParams{OrgID: journalOrganizationID, StartDate: start.Format("2006-01-02"), EndDate: endDate})
		if err != nil {
			return d, err
		}
		var sums [4]int64
		for _, account := range balances {
			idx := -1
			switch {
			case account.Name == "Cash" && account.Type == "asset":
				idx = 0
			case account.Name == "Accounts Receivable" && account.Type == "asset":
				idx = 1
			case account.Name == "Accounts Payable" && account.Type == "liability":
				idx = 2
			}
			if idx >= 0 {
				sums[idx] += ledger.Balance(account.Type, account.Debits, account.Credits)
				if i == 0 {
					d.Metrics[idx].Accounts = append(d.Metrics[idx].Accounts, account)
					d.Metrics[idx].Available = true
				}
			}
		}
		for _, account := range income {
			if account.Type == "revenue" || account.Type == "expense" {
				value := ledger.Balance(account.Type, account.Debits, account.Credits)
				if account.Type == "expense" {
					value = -value
				}
				sums[3] += value
				if i == 0 {
					d.Metrics[3].Accounts = append(d.Metrics[3].Accounts, account)
					d.Metrics[3].Available = true
				}
			}
		}
		for j := range d.Metrics {
			d.Metrics[j].Trend = append(d.Metrics[j].Trend, sums[j])
			if i == 0 {
				d.Metrics[j].Value = sums[j]
			}
		}
		d.Months = append(d.Months, start.Format("Jan 2006"))
	}
	d.Flow, err = a.queries.DashboardCashFlow(ctx, db.DashboardCashFlowParams{OrgID: journalOrganizationID, StartDate: month.AddDate(0, -5, 0).Format("2006-01-02"), EndDate: today.Format("2006-01-02")})
	if err != nil {
		return d, err
	}
	d.Transactions, err = a.queries.DashboardRecentTransactions(ctx, db.DashboardRecentTransactionsParams{OrgID: journalOrganizationID, EndDate: today.Format("2006-01-02")})
	return d, err
}
