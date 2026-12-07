-- Analytics result snapshots are calculated by Python and saved by Go.

-- name: GetAnalyticsRun :one
SELECT *
FROM analytics_runs
WHERE organization_id = ?;

-- name: UpsertAnalyticsRun :one
INSERT INTO analytics_runs (
  organization_id,
  source_transaction_id,
  forecast_days,
  observation_days,
  model,
  result_json
) VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT (organization_id) DO UPDATE SET
  created_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now'),
  source_transaction_id = excluded.source_transaction_id,
  forecast_days = excluded.forecast_days,
  observation_days = excluded.observation_days,
  model = excluded.model,
  result_json = excluded.result_json
RETURNING *;

-- name: LatestTransactionID :one
SELECT CAST(COALESCE(MAX(id), 0) AS INTEGER) AS latest_transaction_id
FROM transactions
WHERE organization_id = ?;

-- name: ListReviewedSignalKeys :many
SELECT signal_key
FROM review_resolutions
WHERE organization_id = ?
ORDER BY signal_key;

-- name: MarkSignalReviewed :exec
INSERT INTO review_resolutions (organization_id, signal_key)
VALUES (?, ?)
ON CONFLICT (organization_id, signal_key) DO UPDATE SET
  reviewed_at = strftime('%Y-%m-%dT%H:%M:%fZ', 'now');

-- name: ClearSignalReview :exec
DELETE FROM review_resolutions
WHERE organization_id = ?
  AND signal_key = ?;