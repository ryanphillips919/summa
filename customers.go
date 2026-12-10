package main

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"summa/internal/db"
	"summa/views"

	"github.com/go-chi/chi/v5"
)

func (a *App) customerRoutes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", a.customerHandler)
	r.Get("/{id}/edit", a.customerEditHandler)
	r.Post("/", a.customerCreateHandler)
	r.Post("/{id}", a.customerSaveHandler)
	return r
}

func (a *App) customerHandler(w http.ResponseWriter, r *http.Request) {
	customers, err := a.queries.ListCustomers(r.Context(), invoiceOrganizationID)
	if err != nil {
		log.Printf("load customers: %v", err)
		http.Error(w, "Could not load customers.", http.StatusInternalServerError)
		return
	}
	if err := views.CustomersPage(customers, db.Customer{}, r.URL.Query().Get("message")).Render(r.Context(), w); err != nil {
		log.Printf("render customers: %v", err)
	}
}

func (a *App) customerEditHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "Invalid customer.", http.StatusBadRequest)
		return
	}
	customer, err := a.queries.GetCustomer(r.Context(), db.GetCustomerParams{OrganizationID: invoiceOrganizationID, CustomerID: id})
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		log.Printf("load customer: %v", err)
		http.Error(w, "Could not load customer.", http.StatusInternalServerError)
		return
	}
	customers, err := a.queries.ListCustomers(r.Context(), invoiceOrganizationID)
	if err != nil {
		http.Error(w, "Could not load customers.", http.StatusInternalServerError)
		return
	}
	if err := views.CustomersPage(customers, customer, "").Render(r.Context(), w); err != nil {
		log.Printf("render customer: %v", err)
	}
}

func (a *App) customerCreateHandler(w http.ResponseWriter, r *http.Request) {
	a.customerWriteHandler(w, r, false)
}
func (a *App) customerSaveHandler(w http.ResponseWriter, r *http.Request) {
	a.customerWriteHandler(w, r, true)
}

func (a *App) customerWriteHandler(w http.ResponseWriter, r *http.Request, update bool) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid customer.", http.StatusBadRequest)
		return
	}
	optional := func(key string) sql.NullString {
		value := strings.TrimSpace(r.FormValue(key))
		return sql.NullString{String: value, Valid: value != ""}
	}
	customer := db.Customer{OrganizationID: invoiceOrganizationID, Name: strings.TrimSpace(r.FormValue("name")), Email: optional("email"), Phone: optional("phone"), ContactPerson: optional("contact_person"), Notes: optional("notes")}
	if update {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil || id <= 0 {
			http.Error(w, "Invalid customer.", http.StatusBadRequest)
			return
		}
		customer.ID = id
	}
	if customer.Name == "" {
		customers, err := a.queries.ListCustomers(r.Context(), invoiceOrganizationID)
		if err != nil {
			http.Error(w, "Could not load customers.", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		if err := views.CustomersPage(customers, customer, "Name is required.").Render(r.Context(), w); err != nil {
			log.Printf("render customer validation: %v", err)
		}
		return
	}
	var err error
	if update {
		_, err = a.queries.UpdateCustomer(r.Context(), db.UpdateCustomerParams{OrganizationID: invoiceOrganizationID, CustomerID: customer.ID, Name: customer.Name, Email: customer.Email, Phone: customer.Phone, ContactPerson: customer.ContactPerson, Notes: customer.Notes})
	} else {
		_, err = a.queries.CreateCustomer(r.Context(), db.CreateCustomerParams{OrganizationID: invoiceOrganizationID, Name: customer.Name, Email: customer.Email, Phone: customer.Phone, ContactPerson: customer.ContactPerson, Notes: customer.Notes})
	}
	if errors.Is(err, sql.ErrNoRows) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		log.Printf("save customer: %v", err)
		http.Error(w, "Could not save customer.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/customers/?message="+url.QueryEscape("Customer saved."), http.StatusSeeOther)
}
