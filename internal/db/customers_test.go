package db

import (
	"database/sql"
	"testing"
)

func TestCustomersBelongToOrganizations(t *testing.T) {
	conn := newTestDB(t)
	queries := New(conn)

	firstOrg, err := queries.CreateOrganization(t.Context(), "First organization")
	if err != nil {
		t.Fatalf("create first organization: %v", err)
	}
	secondOrg, err := queries.CreateOrganization(t.Context(), "Second organization")
	if err != nil {
		t.Fatalf("create second organization: %v", err)
	}

	firstCustomer, err := queries.CreateCustomer(t.Context(), CreateCustomerParams{
		OrganizationID: firstOrg.ID,
		Name:           "Alice",
		Email:          sql.NullString{String: "alice@example.com", Valid: true},
	})
	if err != nil {
		t.Fatalf("create first customer: %v", err)
	}
	_, err = queries.CreateCustomer(t.Context(), CreateCustomerParams{
		OrganizationID: secondOrg.ID,
		Name:           "Bob",
	})
	if err != nil {
		t.Fatalf("create second customer: %v", err)
	}

	customers, err := queries.ListCustomers(t.Context(), firstOrg.ID)
	if err != nil {
		t.Fatalf("list first organization's customers: %v", err)
	}
	if len(customers) != 1 {
		t.Fatalf("got %d customers for first organization, want 1", len(customers))
	}
	if customers[0] != firstCustomer {
		t.Errorf("got customer %+v, want %+v", customers[0], firstCustomer)
	}
}

func TestCustomerDetailsCanBeSavedAndCleared(t *testing.T) {
	queries := New(newTestDB(t))
	org, err := queries.CreateOrganization(t.Context(), "Organization")
	if err != nil {
		t.Fatal(err)
	}
	phone := sql.NullString{String: "555-0101", Valid: true}
	contact := sql.NullString{String: "Alex", Valid: true}
	notes := sql.NullString{String: "Email invoices", Valid: true}
	customer, err := queries.CreateCustomer(t.Context(), CreateCustomerParams{
		Name: "Customer", Phone: phone, ContactPerson: contact, Notes: notes, OrganizationID: org.ID,
	})
	if err != nil {
		t.Fatal(err)
	}
	if customer.Phone != phone || customer.ContactPerson != contact || customer.Notes != notes {
		t.Fatalf("customer details were not saved: %+v", customer)
	}
	_, err = queries.UpdateCustomer(t.Context(), UpdateCustomerParams{OrganizationID: org.ID, ID: customer.ID, Name: "Renamed", Phone: phone, ContactPerson: contact})
	if err != nil {
		t.Fatal(err)
	}
	got, err := queries.GetCustomer(t.Context(), GetCustomerParams{OrganizationID: org.ID, ID: customer.ID})
	if err != nil {
		t.Fatal(err)
	}
	if got.Phone != phone || got.ContactPerson != contact || got.Notes.Valid {
		t.Errorf("customer details were not updated: %+v", got)
	}
}
