// Package auth implements Discord OAuth2 login and cookie-based sessions.
// No passwords are stored: identity comes from Discord, and users are matched
// on Discord's permanent numeric ID.
package auth

import (
	"crypto/subtle"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"campaign/internal/httpx"
	"campaign/internal/users"
)

const (
	sessionCookieName = "campaign_session"
	stateCookieName   = "campaign_oauth_state"
)

type Settings struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

type Authenticator struct {
	settings      Settings
	sessions      SessionStore
	users         *users.Service
	client        *http.Client
	secureCookies bool
}

func New(settings Settings, sessions SessionStore, userService *users.Service) *Authenticator {
	return &Authenticator{
		settings:      settings,
		sessions:      sessions,
		users:         userService,
		client:        &http.Client{Timeout: 10 * time.Second},
		secureCookies: strings.HasPrefix(settings.RedirectURL, "https://"),
	}
}

// RegisterPublic adds the routes that must work before login.
func (authenticator *Authenticator) RegisterPublic(router *http.ServeMux) {
	router.HandleFunc("GET /auth/discord/login", authenticator.login)
	router.HandleFunc("GET /auth/discord/callback", authenticator.callback)
}

// RegisterAPI adds routes that live behind Require.
func (authenticator *Authenticator) RegisterAPI(router *http.ServeMux) {
	router.HandleFunc("GET /api/me", authenticator.me)
	router.HandleFunc("POST /api/logout", authenticator.logout)
}

// Require rejects requests without a valid session and puts the current user
// into the request context. The user is re-read on every request, so changes
// such as is_admin take effect immediately.
func (authenticator *Authenticator) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if cookie, failure := request.Cookie(sessionCookieName); failure == nil {
			if userID, found := authenticator.sessions.Lookup(cookie.Value); found {
				if user, lookupFailure := authenticator.users.Get(request.Context(), userID); lookupFailure == nil {
					next.ServeHTTP(writer, request.WithContext(users.NewContext(request.Context(), user)))
					return
				}
			}
		}
		httpx.Error(writer, http.StatusUnauthorized, "login required")
	})
}

func (authenticator *Authenticator) login(writer http.ResponseWriter, request *http.Request) {
	if authenticator.settings.ClientID == "" {
		httpx.Error(writer, http.StatusServiceUnavailable, "Discord login is not configured on this server")
		return
	}
	state, failure := randomToken()
	if failure != nil {
		httpx.WriteFailure(writer, failure)
		return
	}
	http.SetCookie(writer, &http.Cookie{
		Name: stateCookieName, Value: state, Path: "/auth/", MaxAge: 600,
		HttpOnly: true, Secure: authenticator.secureCookies, SameSite: http.SameSiteLaxMode,
	})
	query := url.Values{
		"response_type": {"code"},
		"client_id":     {authenticator.settings.ClientID},
		"scope":         {"identify"},
		"redirect_uri":  {authenticator.settings.RedirectURL},
		"state":         {state},
		"prompt":        {"none"}, // skip the approval screen for users who already approved
	}
	http.Redirect(writer, request, discordAuthorizeURL+"?"+query.Encode(), http.StatusFound)
}

func (authenticator *Authenticator) callback(writer http.ResponseWriter, request *http.Request) {
	stateCookie, failure := request.Cookie(stateCookieName)
	returned := request.URL.Query().Get("state")
	if failure != nil || returned == "" || subtle.ConstantTimeCompare([]byte(stateCookie.Value), []byte(returned)) != 1 {
		httpx.Error(writer, http.StatusBadRequest, "invalid login state, please try signing in again")
		return
	}
	http.SetCookie(writer, &http.Cookie{Name: stateCookieName, Value: "", Path: "/auth/", MaxAge: -1})

	code := request.URL.Query().Get("code")
	if code == "" { // user declined on Discord's consent screen
		http.Redirect(writer, request, "/", http.StatusFound)
		return
	}

	profile, failure := authenticator.fetchProfile(request.Context(), code)
	if failure != nil {
		log.Printf("discord login failed: %v", failure)
		httpx.Error(writer, http.StatusBadGateway, "could not complete Discord login")
		return
	}
	user, failure := authenticator.users.UpsertFromDiscord(request.Context(), profile)
	if failure != nil {
		httpx.WriteFailure(writer, failure)
		return
	}
	token, failure := authenticator.sessions.Create(user.ID)
	if failure != nil {
		httpx.WriteFailure(writer, failure)
		return
	}
	http.SetCookie(writer, &http.Cookie{
		Name: sessionCookieName, Value: token, Path: "/", MaxAge: int(sessionLifetime.Seconds()),
		HttpOnly: true, Secure: authenticator.secureCookies, SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(writer, request, "/", http.StatusFound)
}

func (authenticator *Authenticator) me(writer http.ResponseWriter, request *http.Request) {
	user, found := users.FromContext(request.Context())
	if !found {
		httpx.Error(writer, http.StatusUnauthorized, "login required")
		return
	}
	httpx.JSON(writer, http.StatusOK, user)
}

func (authenticator *Authenticator) logout(writer http.ResponseWriter, request *http.Request) {
	if cookie, failure := request.Cookie(sessionCookieName); failure == nil {
		authenticator.sessions.Delete(cookie.Value)
	}
	http.SetCookie(writer, &http.Cookie{Name: sessionCookieName, Value: "", Path: "/", MaxAge: -1})
	writer.WriteHeader(http.StatusNoContent)
}
