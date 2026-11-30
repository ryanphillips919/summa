-- +goose Up
CREATE TABLE analytics_runs (
  organization_id       INTEGER PRIMARY KEY REFERENCES organizations(id),
  created_at            TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
  source_transaction_id INTEGER NOT NULL CHECK (source_transaction_id >= 0),
  forecast_days         INTEGER NOT NULL CHECK (forecast_days BETWEEN 1 AND 90),
  observation_days      INTEGER NOT NULL CHECK (observation_days > 0),
  model                 TEXT NOT NULL,
  result_json           TEXT NOT NULL CHECK (json_valid(result_json))
);

-- +goose Down
DROP TABLE analytics_runs;