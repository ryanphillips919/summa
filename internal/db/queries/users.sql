-- Queries for users, sign-in and invitations.

-- CreateUser adds a person to an organization. Pass a password hash, a
-- Google sub, or both; leave the other NULL.
-- name: CreateUser :one
INSERT INTO users (organization_id, role, name, email, email_verified_at, password_hash, google_sub)
VALUES (?, ?, ?, ?, ?, ?, ?)
RETURNING *;

-- GetUser returns one user by id (used by the session middleware).
-- name: GetUser :one
SELECT * FROM users WHERE id = ?;

-- GetUserByEmail finds a user for password login and for Google auto-linking.
-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = ?;

-- GetUserByGoogleSub finds a user who has signed in with Google before.
-- name: GetUserByGoogleSub :one
SELECT * FROM users WHERE google_sub = ?;

-- LinkGoogleToUser attaches a Google account to an existing user. If their
-- email was never verified, the password is cleared, because whoever set it
-- may not own the address.
-- name: LinkGoogleToUser :exec
UPDATE users
SET google_sub        = sqlc.arg(google_sub),
    password_hash     = CASE WHEN email_verified_at IS NULL THEN NULL ELSE password_hash END,
    email_verified_at = COALESCE(email_verified_at, strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
WHERE id = sqlc.arg(user_id);

-- CreateInvitation saves the hash of a new invitation link's token.
-- name: CreateInvitation :exec
INSERT INTO invitations (token_hash, organization_id, expires_at) VALUES (?, ?, ?);

-- UseInvitation consumes an unexpired invitation and returns its
-- organization. No row back means the link is invalid, expired or used.
-- name: UseInvitation :one
DELETE FROM invitations
WHERE token_hash = ?
  AND expires_at > strftime('%Y-%m-%dT%H:%M:%fZ', 'now')
RETURNING organization_id;
