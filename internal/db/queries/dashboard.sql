-- name: GetOrganization :one
SELECT * FROM organizations WHERE id = ?;

-- name: DashboardAccountTotals :many
SELECT a.id, a.name, a.type,
 CAST(COALESCE(SUM(CASE WHEN e.direction = 'debit' THEN e.amount ELSE 0 END), 0) AS INTEGER) AS debits,
 CAST(COALESCE(SUM(CASE WHEN e.direction = 'credit' THEN e.amount ELSE 0 END), 0) AS INTEGER) AS credits
FROM accounts a
LEFT JOIN entries e ON e.account_id = a.id AND e.transaction_id IN (
 SELECT tx.id FROM transactions tx WHERE tx.organization_id = sqlc.arg(org_id)
 AND tx.date >= sqlc.arg(start_date) AND tx.date <= sqlc.arg(end_date)
)
WHERE a.organization_id = sqlc.arg(org_id)
GROUP BY a.id ORDER BY a.name;

-- name: DashboardCashFlow :many
SELECT substr(t.date, 1, 7) AS month,
 CAST(SUM(CASE WHEN e.direction = 'debit' THEN e.amount ELSE 0 END) AS INTEGER) AS inflow,
 CAST(SUM(CASE WHEN e.direction = 'credit' THEN e.amount ELSE 0 END) AS INTEGER) AS outflow
FROM transactions t JOIN entries e ON e.transaction_id = t.id
JOIN accounts a ON a.id = e.account_id AND a.organization_id = t.organization_id
WHERE t.organization_id = sqlc.arg(org_id) AND a.name = 'Cash' AND a.type = 'asset'
 AND t.date >= sqlc.arg(start_date) AND t.date <= sqlc.arg(end_date)
GROUP BY substr(t.date, 1, 7) ORDER BY month;

-- name: DashboardRecentTransactions :many
SELECT * FROM transactions WHERE organization_id = sqlc.arg(org_id)
  AND date <= sqlc.arg(end_date) ORDER BY date DESC, id DESC LIMIT 5;
