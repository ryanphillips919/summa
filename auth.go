package main

import (
	//"fmt"
	"net/http"

	//"summa/internal/security"

	"github.com/go-chi/chi/v5"
)

func (a *App) authRoutes() chi.Router {
	r := chi.NewRouter()
	r.Get("/login", loginHandler)
	r.Get("/signup", signupHandler)
	r.Post("/login", loginPostHandler)
	r.Post("/signup", signupPostHandler)
	r.Post("/logout", logoutHandler)
	r.Post("/reset", resetHandler)
	return r
}

func loginHandler(w http.ResponseWriter, r *http.Request) {}

func signupHandler(w http.ResponseWriter, r *http.Request) {}

func loginPostHandler(w http.ResponseWriter, r *http.Request) {}

func signupPostHandler(w http.ResponseWriter, r *http.Request) {}

func logoutHandler(w http.ResponseWriter, r *http.Request) {}

func resetHandler(w http.ResponseWriter, r *http.Request) {}
