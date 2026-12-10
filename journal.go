package main

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"summa/internal/db"
	"summa/internal/ledger"
	"summa/views"

	"github.com/go-chi/chi/v5"
)

// The demo database has one organization. Replace this with the signed-in
// user's organization once authentication and roles exist.
const journalOrganizationID int64 = 1

func (a *App) journalRoutes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", a.journalHandler)
	r.Post("/", a.journalPostHandler)
	return r
}

func (a *App) journalHandler(w http.ResponseWriter, r *http.Request) {
	form := views.JournalForm{
		Open:  r.URL.Query().Get("adjust") == "1",
		Date:  time.Now().Format("2006-01-02"),
		Lines: []views.JournalFormLine{{}, {}},
	}
	a.renderJournal(w, r, form, r.URL.Query().Get("posted") == "1", http.StatusOK)
}

func (a *App) journalPostHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "could not read journal entry", http.StatusBadRequest)
		return
	}

	form := views.JournalForm{
		Open:        true,
		Date:        strings.TrimSpace(r.FormValue("date")),
		Description: strings.TrimSpace(r.FormValue("description")),
	}

	accountIDs := r.Form["account_id"]
	debits := r.Form["debit"]
	credits := r.Form["credit"]

	if len(accountIDs) != len(debits) || len(accountIDs) != len(credits) {
		form.Error = "Each adjustment line needs an account, debit, and credit field."
		a.renderJournal(w, r, form, false, http.StatusUnprocessableEntity)
		return
	}

	for i := range accountIDs {
		form.Lines = append(form.Lines, views.JournalFormLine{
			AccountID: accountIDs[i],
			Debit:     debits[i],
			Credit:    credits[i],
		})
	}

	date, err := time.Parse("2006-01-02", form.Date)
	if err != nil || date.Format("2006-01-02") != form.Date {
		form.Error = "Enter a valid transaction date."
	} else if form.Description == "" {
		form.Error = "Add a short description for this adjustment."
	}

	if form.Error != "" {
		a.renderJournal(w, r, form, false, http.StatusUnprocessableEntity)
		return
	}

	accounts, err := a.queries.ListAccounts(r.Context(), journalOrganizationID)
	if err != nil {
		a.journalServerError(w, err)
		return
	}

	allowedAccounts := make(map[int64]struct{}, len(accounts))
	for _, account := range accounts {
		allowedAccounts[account.ID] = struct{}{}
	}

	entries := make([]db.CreateEntryParams, 0, len(form.Lines))
	for _, line := range form.Lines {
		accountID, accountErr := strconv.ParseInt(line.AccountID, 10, 64)
		debit, debitErr := parseCents(line.Debit)
		credit, creditErr := parseCents(line.Credit)

		if accountErr != nil || accountID < 1 {
			form.Error = "Choose an account for every adjustment line."
			break
		}
		if _, found := allowedAccounts[accountID]; !found {
			form.Error = "One selected account is not available to this organization."
			break
		}
		if debitErr != nil || creditErr != nil ||
			(debit > 0 && credit > 0) ||
			(debit == 0 && credit == 0) {
			form.Error = "Enter a positive amount on exactly one side of each line."
			break
		}

		if debit > 0 {
			entries = append(entries, db.CreateEntryParams{
				AccountID: accountID,
				Direction: "debit",
				Amount:    debit,
			})
		} else {
			entries = append(entries, db.CreateEntryParams{
				AccountID: accountID,
				Direction: "credit",
				Amount:    credit,
			})
		}
	}

	if form.Error != "" {
		a.renderJournal(w, r, form, false, http.StatusUnprocessableEntity)
		return
	}
	if len(entries) < 2 {
		form.Error = "An adjustment needs at least two lines."
		a.renderJournal(w, r, form, false, http.StatusUnprocessableEntity)
		return
	}

	_, err = ledger.Post(r.Context(), a.sqlDB, db.CreateTransactionParams{
		OrganizationID: journalOrganizationID,
		Date:           form.Date,
		Description:    form.Description,
	}, entries)
	if err != nil {
		form.Error = "This adjustment could not be posted. Confirm that it is balanced and try again."
		a.renderJournal(w, r, form, false, http.StatusUnprocessableEntity)
		return
	}

	http.Redirect(w, r, "/journal?posted=1", http.StatusSeeOther)
}

func (a *App) renderJournal(
	w http.ResponseWriter,
	r *http.Request,
	form views.JournalForm,
	posted bool,
	status int,
) {
	rows, err := a.queries.ListJournalEntries(r.Context(), journalOrganizationID)
	if err != nil {
		a.journalServerError(w, err)
		return
	}

	totals, err := a.queries.AccountTotals(r.Context(), journalOrganizationID)
	if err != nil {
		a.journalServerError(w, err)
		return
	}

	accounts, err := a.queries.ListAccounts(r.Context(), journalOrganizationID)
	if err != nil {
		a.journalServerError(w, err)
		return
	}

	w.WriteHeader(status)
	if err := views.JournalPage(rows, totals, accounts, form, posted).Render(r.Context(), w); err != nil {
		fmt.Printf("render journal: %v\n", err)
	}
}

func (a *App) journalServerError(w http.ResponseWriter, err error) {
	fmt.Printf("load journal: %v\n", err)
	http.Error(w, "could not load the general journal", http.StatusInternalServerError)
}

var moneyPattern = regexp.MustCompile(`^\d+(?:\.\d{1,2})?$`)

func parseCents(value string) (int64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, nil
	}
	if !moneyPattern.MatchString(value) {
		return 0, fmt.Errorf("invalid amount")
	}

	parts := strings.SplitN(value, ".", 2)
	dollars, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || dollars > (1<<63-1)/100 {
		return 0, fmt.Errorf("amount is too large")
	}

	cents := int64(0)
	if len(parts) == 2 {
		fraction := parts[1] + "0"
		cents, err = strconv.ParseInt(fraction[:2], 10, 64)
		if err != nil {
			return 0, fmt.Errorf("invalid amount")
		}
	}

	if dollars > (1<<63-1-cents)/100 {
		return 0, fmt.Errorf("amount is too large")
	}

	return dollars*100 + cents, nil
}
