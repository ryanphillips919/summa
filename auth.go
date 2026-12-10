package main

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"summa/internal/db"
	"summa/internal/security"
	"summa/views"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-chi/chi/v5"
	"github.com/starfederation/datastar-go/datastar"

	"golang.org/x/oauth2"
)

func (a *App) authRoutes() chi.Router {
	r := chi.NewRouter()
	r.Get("/", a.authHandler)
	r.Get("/login", a.loginHandler)
	r.Get("/signup", a.signupHandler)
	r.Post("/login", a.loginPostHandler)
	r.Post("/signup", a.signupPostHandler)
	r.Post("/logout", a.logoutHandler)
	r.Post("/reset", a.resetHandler)
	r.Get("/callback", a.callbackHandler)
	return r
}

func (a *App) authHandler(w http.ResponseWriter, r *http.Request) {
	views.Login().Render(r.Context(), w)
}

func (a *App) signupHandler(w http.ResponseWriter, r *http.Request) {
	views.Signup().Render(r.Context(), w)
}

func (a *App) loginHandler(w http.ResponseWriter, r *http.Request) {
	state, nonce, pkce := security.RandomString(), security.RandomString(), oauth2.GenerateVerifier()
	security.SetCookie(w, "state", state)
	security.SetCookie(w, "nonce", nonce)
	security.SetCookie(w, "pkce", pkce)
	url := a.oidc.Config.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(pkce))
	http.Redirect(w, r, url, http.StatusFound)
}

func (a *App) loginPostHandler(w http.ResponseWriter, r *http.Request) {
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")

	ok := false
	user, err := a.queries.GetUserByEmail(r.Context(), email)
	if err == nil && user.PasswordHash.Valid {
		ok, _ = security.ValidatePassword([]byte(password), user.PasswordHash.String)
	}
	if !ok {
		datastar.NewSSE(w, r).PatchElements(`<div id="indicator">Wrong email or password.</div>`)
		return
	}
	if err := a.startSession(w, r, user.ID); err != nil {
		datastar.NewSSE(w, r).PatchElements(`<div id="indicator">Something went wrong. Please try again.</div>`)
		return
	}
	datastar.NewSSE(w, r).Redirect("/")
}

func (a *App) signupPostHandler(w http.ResponseWriter, r *http.Request) {
	orgName := strings.TrimSpace(r.FormValue("organization"))
	name := strings.TrimSpace(r.FormValue("first-name") + " " + r.FormValue("last-name"))
	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")

	if orgName == "" || name == "" || email == "" {
		datastar.NewSSE(w, r).PatchElements(`<div id="indicator">Please fill in every field.</div>`)
		return
	}
	if len(password) < 12 || len(password) > 128 {
		datastar.NewSSE(w, r).PatchElements(`<div id="indicator">Password must be 12 to 128 characters.</div>`)
		return
	}
	if _, err := a.queries.GetUserByEmail(r.Context(), email); err == nil {
		datastar.NewSSE(w, r).PatchElements(`<div id="indicator">An account with this email already exists.</div>`)
		return
	}

	failed := `<div id="indicator">Something went wrong. Please try again.</div>`

	hash, err := security.GenerateHashPassword([]byte(password))
	if err != nil {
		datastar.NewSSE(w, r).PatchElements(failed)
		return
	}

	tx, err := a.sqlDB.BeginTx(r.Context(), nil)
	if err != nil {
		datastar.NewSSE(w, r).PatchElements(failed)
		return
	}
	defer tx.Rollback()
	q := a.queries.WithTx(tx)

	org, err := q.CreateOrganization(r.Context(), orgName)
	if err != nil {
		datastar.NewSSE(w, r).PatchElements(failed)
		return
	}
	user, err := q.CreateUser(r.Context(), db.CreateUserParams{
		OrganizationID: org.ID,
		Role:           "owner",
		Name:           name,
		Email:          email,
		PasswordHash:   sql.NullString{String: hash, Valid: true},
	})
	if err != nil {
		datastar.NewSSE(w, r).PatchElements(failed)
		return
	}
	if err := tx.Commit(); err != nil {
		datastar.NewSSE(w, r).PatchElements(failed)
		return
	}

	if err := a.startSession(w, r, user.ID); err != nil {
		datastar.NewSSE(w, r).PatchElements(`<div id="indicator">Account created, but sign-in failed. Please log in.</div>`)
		return
	}
	datastar.NewSSE(w, r).Redirect("/")
}

func (a *App) logoutHandler(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie("session_id"); err == nil {
		_ = security.SessionManagerDelete(r.Context(), a.sessions, cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: "session_id", Path: "/", MaxAge: -1, HttpOnly: true, Secure: true})
	datastar.NewSSE(w, r).Redirect("/auth")
}

func (a *App) resetHandler(w http.ResponseWriter, r *http.Request) {
	// TODO need another service like Resend or AWS SES to send reset password emails
}

func (a *App) callbackHandler(w http.ResponseWriter, r *http.Request) {
	state, err := r.Cookie("state")
	if err != nil || r.URL.Query().Get("state") != state.Value {
		http.Error(w, "state mismatch", http.StatusBadRequest)
		return
	}
	pkce, err := r.Cookie("pkce")
	if err != nil {
		http.Error(w, "missing PKCE verifier", http.StatusBadRequest)
		return
	}
	token, err := a.oidc.Config.Exchange(r.Context(), r.URL.Query().Get("code"), oauth2.VerifierOption(pkce.Value))
	if err != nil {
		http.Error(w, "token exchange failed", http.StatusInternalServerError)
		return
	}
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		http.Error(w, "no id_token in response", http.StatusInternalServerError)
		return
	}
	idToken, err := a.oidc.Verifier.Verify(r.Context(), rawIDToken) // signature, iss, aud, exp
	if err != nil {
		http.Error(w, "invalid ID token", http.StatusUnauthorized)
		return
	}
	nonce, err := r.Cookie("nonce")
	if err != nil || idToken.Nonce != nonce.Value {
		http.Error(w, "nonce mismatch", http.StatusBadRequest)
		return
	}
	var claims struct {
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
	}
	if err := idToken.Claims(&claims); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if !claims.EmailVerified {
		http.Error(w, "email not verified", http.StatusForbidden)
		return
	}
	userID, err := a.findOrCreateGoogleUser(r.Context(), idToken.Subject, claims.Email, claims.Name)
	if err != nil {
		http.Error(w, "could not sign in", http.StatusInternalServerError)
		return
	}
	if err := a.startSession(w, r, userID); err != nil {
		http.Error(w, "could not create session", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) findOrCreateGoogleUser(ctx context.Context, sub, email, name string) (int64, error) {
	googleSub := sql.NullString{String: sub, Valid: true}
	user, err := a.queries.GetUserByGoogleSub(ctx, googleSub)
	if err == nil {
		return user.ID, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}

	user, err = a.queries.GetUserByEmail(ctx, email)
	if err == nil {
		err = a.queries.LinkGoogleToUser(ctx, db.LinkGoogleToUserParams{GoogleSub: googleSub, UserID: user.ID})
		return user.ID, err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}

	tx, err := a.sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	q := a.queries.WithTx(tx)

	org, err := q.CreateOrganization(ctx, name+"'s organization")
	if err != nil {
		return 0, err
	}
	now := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	user, err = q.CreateUser(ctx, db.CreateUserParams{
		OrganizationID:  org.ID,
		Role:            "owner",
		Name:            name,
		Email:           email,
		EmailVerifiedAt: sql.NullString{String: now, Valid: true},
		GoogleSub:       googleSub,
	})
	if err != nil {
		return 0, err
	}
	return user.ID, tx.Commit()
}

func (a *App) startSession(w http.ResponseWriter, r *http.Request, userID int64) error {
	token, err := security.GenerateSessionToken()
	if err != nil {
		return err
	}
	// sesionmanagercreate can only take bytes so that's why we need this
	value := []byte(strconv.FormatInt(userID, 10))
	if _, err := security.SessionManagerCreate(r.Context(), a.sessions, token, value); err != nil {
		return err
	}
	http.SetCookie(w, security.SessionCookie(token))
	return nil
}
