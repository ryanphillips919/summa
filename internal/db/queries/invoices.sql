-- name: CreateInvoice :one
INSERT INTO invoices (organization_id, customer_id, number, issue_date, due_date)
VALUES (?, ?, ?, ?, ?) RETURNING *;

-- name: ListInvoices :many
SELECT * FROM invoices WHERE organization_id = ? ORDER BY issue_date DESC, id DESC;

-- name: ListInvoicesWithCustomers :many
SELECT i.id, i.number, i.issue_date, i.due_date, i.posted_transaction_id, c.name AS customer_name,
       CAST(COALESCE(SUM(l.quantity * l.unit_price_cents), 0) AS INTEGER) AS total_cents
FROM invoices i JOIN customers c ON c.id = i.customer_id AND c.organization_id = i.organization_id
LEFT JOIN invoice_lines l ON l.invoice_id = i.id
WHERE i.organization_id = ? GROUP BY i.id ORDER BY i.issue_date DESC, i.id DESC;

-- GetInvoice returns one invoice in an organization.
-- name: GetInvoice :one
SELECT * FROM invoices
WHERE id = sqlc.arg(invoice_id)
  AND organization_id = sqlc.arg(organization_id);

-- GetInvoiceDetails returns an invoice with its customer and total.
-- name: GetInvoiceDetails :one
SELECT i.id, i.number, i.issue_date, i.due_date, i.posted_transaction_id,
       i.customer_id, c.name AS customer_name,
       CAST(COALESCE(SUM(l.quantity * l.unit_price_cents), 0) AS INTEGER) AS total_cents
FROM invoices i
JOIN customers c ON c.id = i.customer_id AND c.organization_id = i.organization_id
LEFT JOIN invoice_lines l ON l.invoice_id = i.id
WHERE i.id = sqlc.arg(invoice_id) AND i.organization_id = sqlc.arg(organization_id)
GROUP BY i.id;

-- MarkInvoicePosted links an invoice to its ledger transaction exactly once.
-- name: MarkInvoicePosted :one
UPDATE invoices
SET posted_transaction_id = sqlc.arg(transaction_id)
WHERE id = sqlc.arg(invoice_id)
  AND organization_id = sqlc.arg(organization_id)
  AND posted_transaction_id IS NULL
RETURNING *;

-- name: UpdateDraftInvoice :one
UPDATE invoices SET customer_id = sqlc.arg(customer_id), number = sqlc.arg(number),
  issue_date = sqlc.arg(issue_date), due_date = sqlc.arg(due_date)
WHERE id = sqlc.arg(invoice_id) AND organization_id = sqlc.arg(organization_id)
  AND posted_transaction_id IS NULL
RETURNING *;

-- name: DeleteDraftInvoice :one
DELETE FROM invoices
WHERE id = sqlc.arg(invoice_id) AND organization_id = sqlc.arg(organization_id)
  AND posted_transaction_id IS NULL
RETURNING id;
