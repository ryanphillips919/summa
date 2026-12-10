-- Queries for organizations and users.

-- CreateOrganization adds a company.
-- name: CreateOrganization :one
INSERT INTO organizations (name) VALUES (?) RETURNING *;
