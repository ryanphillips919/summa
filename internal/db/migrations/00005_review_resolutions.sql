-- +goose Up
CREATE TABLE review_resolutions (
  organization_id INTEGER NOT NULL REFERENCES organizations(id),
  signal_key      TEXT NOT NULL,
  reviewed_at     TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now')),
  PRIMARY KEY (organization_id, signal_key)
);

-- +goose Down
DROP TABLE review_resolutions;