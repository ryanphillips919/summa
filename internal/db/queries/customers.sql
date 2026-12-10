-- name: CreateCustomer :one
INSERT INTO customers (organization_id, name, email, phone, contact_person, notes) VALUES (?, ?, ?, ?, ?, ?) RETURNING *;

-- name: ListCustomers :many
SELECT * FROM customers WHERE organization_id = ? ORDER BY name, id;

-- name: GetCustomer :one
SELECT * FROM customers WHERE organization_id = sqlc.arg(organization_id) AND id = sqlc.arg(customer_id);

-- name: UpdateCustomer :one
UPDATE customers SET name = sqlc.arg(name), email = sqlc.arg(email), phone = sqlc.arg(phone), contact_person = sqlc.arg(contact_person), notes = sqlc.arg(notes)
WHERE organization_id = sqlc.arg(organization_id) AND id = sqlc.arg(customer_id) RETURNING *;
