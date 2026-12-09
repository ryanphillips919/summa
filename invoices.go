package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"summa/internal/db"
	"summa/internal/invoicing"
	"summa/views"

	"github.com/go-chi/chi/v5"
)

// Match the journal until organization selection and authentication exist.
const invoiceOrganizationID int64 = 1

func (a *App) invoiceRoutes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", a.invoiceHandler)
	r.Post("/", a.invoiceCreateHandler)
	r.Post("/customers", a.invoiceCustomerCreateHandler)
	r.Get("/{id}", a.invoiceDetailsHandler)
	r.Post("/{id}/edit", a.invoiceUpdateHandler)
	r.Post("/{id}/delete", a.invoiceDeleteHandler)
	r.Post("/{id}/lines", a.invoiceLineCreateHandler)
	r.Post("/{id}/lines/{lineID}/edit", a.invoiceLineUpdateHandler)
	r.Post("/{id}/lines/{lineID}/delete", a.invoiceLineDeleteHandler)
	r.Post("/{id}/post", a.invoicePostHandler)
	return r
}

func (a *App) invoiceHandler(w http.ResponseWriter, r *http.Request) {
	invoices, err := a.queries.ListInvoicesWithCustomers(r.Context(), invoiceOrganizationID)
	if err != nil {
		log.Printf("load invoices: %v", err)
		http.Error(w, "Could not load invoices.", http.StatusInternalServerError)
		return
	}
	customers, err := a.queries.ListCustomers(r.Context(), invoiceOrganizationID)
	if err != nil {
		http.Error(w, "Could not load customers.", http.StatusInternalServerError)
		return
	}
	views.InvoicesPage(invoices, customers).Render(r.Context(), w)
}

// invoiceCustomerCreateHandler adds the customer needed to create an invoice.
func (a *App) invoiceCustomerCreateHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid customer.", http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	if name == "" {
		http.Error(w, "Enter a customer name.", http.StatusBadRequest)
		return
	}
	if _, err := a.queries.CreateCustomer(r.Context(), db.CreateCustomerParams{OrganizationID: invoiceOrganizationID, Name: name}); err != nil {
		log.Printf("create invoice customer: %v", err)
		http.Error(w, "Could not add customer. Confirm the organization exists.", http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/invoices/", http.StatusSeeOther)
}

func (a *App) invoiceCreateHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid invoice.", http.StatusBadRequest)
		return
	}
	customerID, err := strconv.ParseInt(r.FormValue("customer_id"), 10, 64)
	number := strings.TrimSpace(r.FormValue("number"))
	issueDate := r.FormValue("issue_date")
	dueDate := r.FormValue("due_date")
	_, issueErr := time.Parse("2006-01-02", issueDate)
	_, dueErr := time.Parse("2006-01-02", dueDate)
	if err != nil || customerID <= 0 || number == "" || issueErr != nil || dueErr != nil {
		http.Error(w, "Enter a customer, invoice number, and valid dates.", http.StatusBadRequest)
		return
	}
	invoice, err := a.queries.CreateInvoice(r.Context(), db.CreateInvoiceParams{
		OrganizationID: invoiceOrganizationID,
		CustomerID:     customerID,
		Number:         number,
		IssueDate:      issueDate,
		DueDate:        dueDate,
	})
	if err != nil {
		http.Error(w, "Could not create invoice. Check the customer and invoice number.", http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/invoices/%d", invoice.ID), http.StatusSeeOther)
}

func (a *App) invoiceDetailsHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid invoice.", http.StatusBadRequest)
		return
	}
	invoice, err := a.queries.GetInvoiceDetails(r.Context(), db.GetInvoiceDetailsParams{OrganizationID: invoiceOrganizationID, InvoiceID: id})
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		log.Printf("load invoice: %v", err)
		http.Error(w, "Could not load invoice.", http.StatusInternalServerError)
		return
	}
	lines, err := a.queries.ListInvoiceLines(r.Context(), db.ListInvoiceLinesParams{OrganizationID: invoiceOrganizationID, InvoiceID: id})
	if err != nil {
		http.Error(w, "Could not load invoice lines.", http.StatusInternalServerError)
		return
	}
	accounts, err := a.queries.ListAccounts(r.Context(), invoiceOrganizationID)
	if err != nil {
		http.Error(w, "Could not load accounts.", http.StatusInternalServerError)
		return
	}
	customers, err := a.queries.ListCustomers(r.Context(), invoiceOrganizationID)
	if err != nil {
		http.Error(w, "Could not load customers.", http.StatusInternalServerError)
		return
	}
	views.InvoiceDetailsPage(invoice, lines, accounts, customers).Render(r.Context(), w)
}

func (a *App) invoiceUpdateHandler(w http.ResponseWriter, r *http.Request) {
	id, idErr := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err := r.ParseForm(); err != nil || idErr != nil || id <= 0 {
		http.Error(w, "Invalid invoice.", http.StatusBadRequest)
		return
	}
	customerID, err := strconv.ParseInt(r.FormValue("customer_id"), 10, 64)
	number := strings.TrimSpace(r.FormValue("number"))
	issueDate, dueDate := r.FormValue("issue_date"), r.FormValue("due_date")
	_, issueErr := time.Parse("2006-01-02", issueDate)
	_, dueErr := time.Parse("2006-01-02", dueDate)
	if err != nil || customerID <= 0 || number == "" || issueErr != nil || dueErr != nil {
		http.Error(w, "Enter a customer, invoice number, and valid dates.", http.StatusBadRequest)
		return
	}
	_, err = a.queries.UpdateDraftInvoice(r.Context(), db.UpdateDraftInvoiceParams{
		InvoiceID: id, OrganizationID: invoiceOrganizationID, CustomerID: customerID, Number: number, IssueDate: issueDate, DueDate: dueDate,
	})
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Invoice not found or already posted.", http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, "Could not update invoice. Check the customer and invoice number.", http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/invoices/%d", id), http.StatusSeeOther)
}

func (a *App) invoiceDeleteHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid invoice.", http.StatusBadRequest)
		return
	}
	err = invoicing.DeleteDraft(r.Context(), a.sqlDB, invoiceOrganizationID, id)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Invoice not found or already posted.", http.StatusConflict)
		return
	}
	if err != nil {
		log.Printf("delete invoice: %v", err)
		http.Error(w, "Could not delete invoice.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/invoices/", http.StatusSeeOther)
}

// invoiceLineInput applies the same validation to newly added and edited lines.
func invoiceLineInput(r *http.Request) (string, int64, int64, error) {
	if err := r.ParseForm(); err != nil {
		return "", 0, 0, err
	}
	description := strings.TrimSpace(r.FormValue("description"))
	quantity, quantityErr := strconv.ParseInt(r.FormValue("quantity"), 10, 64)
	whole, fraction, hasDecimal := strings.Cut(strings.TrimSpace(r.FormValue("unit_price")), ".")
	if description == "" || quantityErr != nil || quantity <= 0 || whole == "" || strings.Trim(whole, "0123456789") != "" || strings.Trim(fraction, "0123456789") != "" || len(fraction) > 2 || (hasDecimal && fraction == "") {
		return "", 0, 0, errors.New("invalid invoice line")
	}
	for len(fraction) < 2 {
		fraction += "0"
	}
	digits := strings.TrimLeft(whole+fraction, "0")
	if digits == "" {
		digits = "0"
	}
	price, err := strconv.ParseInt(digits, 10, 64)
	return description, quantity, price, err
}

func (a *App) invoiceLineCreateHandler(w http.ResponseWriter, r *http.Request) {
	id, idErr := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	description, quantity, price, err := invoiceLineInput(r)
	if err != nil || idErr != nil || id <= 0 {
		http.Error(w, "Enter a description, positive whole quantity, and valid unit price.", http.StatusBadRequest)
		return
	}
	_, err = a.queries.CreateInvoiceLine(r.Context(), db.CreateInvoiceLineParams{OrganizationID: invoiceOrganizationID, InvoiceID: id, Description: description, Quantity: quantity, UnitPriceCents: price})
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Invoice not found, already posted, or total is too large.", http.StatusConflict)
		return
	}
	if err != nil {
		log.Printf("create invoice line: %v", err)
		http.Error(w, "Could not add invoice line.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/invoices/%d", id), http.StatusSeeOther)
}

func (a *App) invoiceLineUpdateHandler(w http.ResponseWriter, r *http.Request) {
	id, idErr := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	lineID, lineErr := strconv.ParseInt(chi.URLParam(r, "lineID"), 10, 64)
	description, quantity, price, err := invoiceLineInput(r)
	if err != nil || idErr != nil || lineErr != nil || id <= 0 || lineID <= 0 {
		http.Error(w, "Enter a description, positive whole quantity, and valid unit price.", http.StatusBadRequest)
		return
	}
	_, err = a.queries.UpdateDraftInvoiceLine(r.Context(), db.UpdateDraftInvoiceLineParams{OrganizationID: invoiceOrganizationID, InvoiceID: id, LineID: lineID, Description: description, Quantity: quantity, UnitPriceCents: price})
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Line not found, invoice already posted, or total is too large.", http.StatusConflict)
		return
	}
	if err != nil {
		log.Printf("update invoice line: %v", err)
		http.Error(w, "Could not update invoice line.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/invoices/%d", id), http.StatusSeeOther)
}

func (a *App) invoiceLineDeleteHandler(w http.ResponseWriter, r *http.Request) {
	id, idErr := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	lineID, lineErr := strconv.ParseInt(chi.URLParam(r, "lineID"), 10, 64)
	if idErr != nil || lineErr != nil || id <= 0 || lineID <= 0 {
		http.Error(w, "Invalid invoice line.", http.StatusBadRequest)
		return
	}
	_, err := a.queries.DeleteDraftInvoiceLine(r.Context(), db.DeleteDraftInvoiceLineParams{OrganizationID: invoiceOrganizationID, InvoiceID: id, LineID: lineID})
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "Line not found or invoice already posted.", http.StatusConflict)
		return
	}
	if err != nil {
		log.Printf("delete invoice line: %v", err)
		http.Error(w, "Could not delete invoice line.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/invoices/%d", id), http.StatusSeeOther)
}

func (a *App) invoicePostHandler(w http.ResponseWriter, r *http.Request) {
	id, idErr := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err := r.ParseForm(); err != nil || idErr != nil || id <= 0 {
		http.Error(w, "Invalid invoice.", http.StatusBadRequest)
		return
	}
	receivableID, receivableErr := strconv.ParseInt(r.FormValue("receivable_account_id"), 10, 64)
	revenueID, revenueErr := strconv.ParseInt(r.FormValue("revenue_account_id"), 10, 64)
	if receivableErr != nil || revenueErr != nil || receivableID <= 0 || revenueID <= 0 {
		http.Error(w, "Choose receivable and revenue accounts.", http.StatusBadRequest)
		return
	}
	_, err := invoicing.PostInvoice(r.Context(), a.sqlDB, invoiceOrganizationID, id, receivableID, revenueID)
	if err != nil {
		log.Printf("post invoice: %v", err)
		http.Error(w, "Could not post invoice. Check its total, status, and selected accounts.", http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/invoices/%d", id), http.StatusSeeOther)
}
