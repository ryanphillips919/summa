-- +goose Up
-- no alter table support on foreign keys so we must rebuild users table.
DROP TABLE users;

-- User table with additional data, we need email verified at for auto-linking to google sign in, google_sub is google id from OIDC.
CREATE TABLE users (
  id                INTEGER PRIMARY KEY,
  organization_id   INTEGER NOT NULL REFERENCES organizations(id),
  role              TEXT NOT NULL DEFAULT 'member' CHECK (role IN ('owner', 'member')),
  name              TEXT NOT NULL,
  email             TEXT NOT NULL UNIQUE COLLATE NOCASE,
  email_verified_at TEXT,
  password_hash     TEXT,
  google_sub        TEXT UNIQUE
);

-- create invitation link for new users to join already created organizations
CREATE TABLE invitations (
  token_hash      BLOB PRIMARY KEY,
  organization_id INTEGER NOT NULL REFERENCES organizations(id),
  expires_at      TEXT NOT NULL
);

-- +goose Down
DROP TABLE invitations;
DROP TABLE users;

CREATE TABLE users (
  id    INTEGER PRIMARY KEY,
  email TEXT NOT NULL UNIQUE,
  name  TEXT NOT NULL
);
