package main

import (
	"net/http"

	"summa/internal/db"
	"summa/views"

	"github.com/go-chi/chi/v5"
)

func (a *App) homepageRoutes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", a.homepageHandler)
	return r
}

func (a *App) homepageHandler(w http.ResponseWriter, r *http.Request) {
	views.HomePage(sampleDashboardData()).Render(r.Context(), w)
}

func sampleDashboardData() views.DashboardData {
	return views.DashboardData{
		Organization: "Acme Corporation", UserName: "User", Period: "Sep 1, 2026 – Sep 30, 2026",
		Metrics: []views.DashboardMetric{
			// Trend is the last six month-end values in cents. Accounts stands in
			// for a.queries.AccountTotals until the dashboard reads the ledger;
			// each card's accounts add up to its value.
			{
				Key: "cash", Label: "Cash position", Value: "$125,430", Change: "+12% vs. last month", Direction: "↑", Tone: "positive",
				Trend: []int64{9240000, 9815000, 10480000, 10830000, 11199000, 12543000},
				Accounts: []db.AccountTotalsRow{
					{ID: 1, Name: "Business savings", Type: "asset", Debits: 2500000, Credits: 0},
					{ID: 2, Name: "Operating checking", Type: "asset", Debits: 41250000, Credits: 31429000},
					{ID: 3, Name: "Petty cash", Type: "asset", Debits: 350000, Credits: 128000},
				},
			},
			{
				Key: "receivables", Label: "Accounts receivable", Value: "$42,800", Change: "8% lower than last month", Direction: "↓", Tone: "positive",
				Trend: []int64{3890000, 4120000, 4475000, 4510000, 4652000, 4280000},
			},
			{
				Key: "payables", Label: "Accounts payable", Value: "$28,650", Change: "15% lower than last month", Direction: "↓", Tone: "positive",
				Trend: []int64{2430000, 2690000, 3145000, 3020000, 3371000, 2865000},
				Accounts: []db.AccountTotalsRow{
					{ID: 4, Name: "Accrued expenses", Type: "liability", Debits: 300000, Credits: 604000},
					{ID: 5, Name: "Credit card payable", Type: "liability", Debits: 850000, Credits: 1268000},
					{ID: 6, Name: "Trade payables", Type: "liability", Debits: 6800000, Credits: 8943000},
				},
			},
			{
				Key: "net-income", Label: "Net income", Value: "$36,210", Change: "+18% vs. last month", Direction: "↑", Tone: "positive",
				Trend: []int64{2410000, 2680000, 3390000, 2840000, 3069000, 3621000},
				Accounts: []db.AccountTotalsRow{
					{ID: 7, Name: "Cost of goods sold", Type: "expense", Debits: 4132000, Credits: 0},
					{ID: 8, Name: "Payroll", Type: "expense", Debits: 2240000, Credits: 0},
					{ID: 9, Name: "Rent", Type: "expense", Debits: 650000, Credits: 0},
					{ID: 10, Name: "Sales revenue", Type: "revenue", Debits: 0, Credits: 9748000},
					{ID: 11, Name: "Service revenue", Type: "revenue", Debits: 0, Credits: 1500000},
					{ID: 12, Name: "Software and subscriptions", Type: "expense", Debits: 315000, Credits: 0},
					{ID: 13, Name: "Travel", Type: "expense", Debits: 290000, Credits: 0},
				},
			},
		},
		CloseTasks: []views.CloseTask{
			{Label: "Reconcile operating checking", Detail: "2 transactions remaining", State: "in-progress", Mark: ""},
			{Label: "Review outstanding invoices", Detail: "5 invoices need follow-up", State: "in-progress", Mark: ""},
			{Label: "Post recurring journal entries", Detail: "Completed Sep 23", State: "complete", Mark: "✓"},
			{Label: "Lock September books", Detail: "Available after checklist is complete", State: "locked", Mark: ""},
		},
		Reviews: []views.ReviewItem{
			{Level: "High", Title: "Possible duplicate vendor bill", Detail: "Office Warehouse · $149.99"},
			{Level: "Review", Title: "Unusually large travel expense", Detail: "Travel Hub · $3,200.00"},
			{Level: "Info", Title: "Three bank transactions unmatched", Detail: "Operating Checking"},
		},
		Aging: []views.AgingBucket{
			{Label: "Current", Amount: "$21,400", Customers: "12 customers", Tone: "current"},
			{Label: "1–30 days", Amount: "$14,200", Customers: "6 customers", Tone: "soon"},
			{Label: "31–60 days", Amount: "$5,800", Customers: "3 customers", Tone: "late"},
			{Label: "Over 60 days", Amount: "$1,400", Customers: "1 customer", Tone: "overdue"},
		},
		Overdue: []views.OverdueInvoice{
			{Customer: "Northwind Dental", Number: "#1037", Amount: "$3,500"},
			{Customer: "Pinecrest Builders", Number: "#1039", Amount: "$3,275"},
			{Customer: "Lumen Labs", Number: "#1033", Amount: "$5,525"},
		},
		Activity: []views.DashboardActivity{
			{Date: "Sep 24", Kind: "Invoice", Description: "INV-2026-089 sent to Acme Retail Group", Amount: "$12,400.00", Tone: "invoice"},
			{Date: "Sep 24", Kind: "Payment", Description: "Customer payment from Ridgewood LLC", Amount: "$7,800.00", Tone: "payment"},
			{Date: "Sep 23", Kind: "Bill", Description: "AWS Hosting", Amount: "$75.00", Tone: "bill"},
			{Date: "Sep 22", Kind: "Journal entry", Description: "JE-2026-142 — Month-end accrual", Amount: "—", Tone: "journal"},
			{Date: "Sep 21", Kind: "Payment", Description: "Vendor payment to Stripe", Amount: "$1,200.00", Tone: "bill"},
		},
	}
}
