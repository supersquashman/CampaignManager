// Package server wires feature packages into one http.Handler.
package server

import (
	"database/sql"
	"net/http"

	"campaign/internal/auth"
	"campaign/internal/characters"
	"campaign/internal/config"
	"campaign/internal/httpx"
	"campaign/internal/missions"
	"campaign/internal/polls"
	"campaign/internal/ui"
	"campaign/internal/users"
)

// func New(cfg config.Config, db *sql.DB) http.Handler {
// 	_ = cfg // pass into feature constructors as needed (DB URL, etc.)

// 	mux := http.NewServeMux()

// 	missions.NewHandler(missions.NewService(missions.NewMemoryRepo())).Register(mux)
// 	characters.NewHandler(characters.NewService(characters.NewSqlRepo(db))).Register(mux)
// 	polls.NewHandler(polls.NewService(polls.NewMemoryRepo())).Register(mux)

// 	// Unmatched /api paths return JSON 404 instead of the SPA's index.html.
// 	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
// 		httpx.Error(w, http.StatusNotFound, "not found")
// 	})
// 	mux.Handle("/", ui.Handler())

//		return httpx.Chain(mux, httpx.Recover, httpx.Logging)
//	}

// most recently commented out
// func New(cfg config.Config, db *sql.DB) http.Handler {
// 	_ = cfg // pass into feature constructors as needed (DB URL, etc.)

// 	mux := http.NewServeMux()

// 	missions.NewHandler(missions.NewService(missions.NewMemoryRepo())).Register(mux)
// 	characters.NewHandler(characters.NewService(characters.NewSqlRepo(db))).Register(mux)
// 	polls.NewHandler(polls.NewService(polls.NewMemoryRepo())).Register(mux)

// 	// Unmatched /api paths return JSON 404 instead of the SPA's index.html.
// 	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
// 		httpx.Error(w, http.StatusNotFound, "not found")
// 	})
// 	mux.Handle("/", ui.Handler())

// 	return httpx.Chain(mux, httpx.Recover, httpx.Logging)
// }

func New(cfg config.Config, db *sql.DB) http.Handler {
	userService := users.NewService(users.NewSqlRepo(db))
	authenticator := auth.New(auth.Settings{
		ClientID:     cfg.DiscordClientID,
		ClientSecret: cfg.DiscordClientSecret,
		RedirectURL:  cfg.DiscordRedirectURL,
	}, auth.NewMemorySessions(), userService) // sessions table: swap in a SQL SessionStore here later

	// Everything registered on api requires a login.
	api := http.NewServeMux()
	authenticator.RegisterAPI(api)
	users.NewHandler(userService).Register(api)
	missions.NewHandler(missions.NewService(missions.NewSqlRepo(db))).Register(api)
	characters.NewHandler(characters.NewService(characters.NewSqlRepo(db), userService)).Register(api)
	polls.NewHandler(polls.NewService(polls.NewMemoryRepo())).Register(api)

	// Unmatched /api paths return JSON 404 instead of the SPA's index.html.
	api.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		httpx.Error(w, http.StatusNotFound, "not found")
	})

	mux := http.NewServeMux()
	authenticator.RegisterPublic(mux)
	mux.Handle("/api/", authenticator.Require(api))
	mux.Handle("/", ui.Handler())

	return httpx.Chain(mux, httpx.Recover, httpx.Logging)
}
