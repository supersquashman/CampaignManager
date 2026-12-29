package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"campaign/internal/users"
)

const (
	discordAuthorizeURL = "https://discord.com/oauth2/authorize"
	discordTokenURL     = "https://discord.com/api/oauth2/token"
	discordProfileURL   = "https://discord.com/api/users/@me"
)

// fetchProfile exchanges the authorization code for a token and reads the user's Discord profile.
func (authenticator *Authenticator) fetchProfile(requestContext context.Context, code string) (users.DiscordProfile, error) {
	form := url.Values{
		"client_id":     {authenticator.settings.ClientID},
		"client_secret": {authenticator.settings.ClientSecret},
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {authenticator.settings.RedirectURL},
	}
	tokenRequest, failure := http.NewRequestWithContext(requestContext, http.MethodPost, discordTokenURL, strings.NewReader(form.Encode()))
	if failure != nil {
		return users.DiscordProfile{}, failure
	}
	tokenRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	var token struct {
		AccessToken string `json:"access_token"`
	}
	if failure := authenticator.doJSON(tokenRequest, &token); failure != nil {
		return users.DiscordProfile{}, fmt.Errorf("token exchange: %w", failure)
	}

	profileRequest, failure := http.NewRequestWithContext(requestContext, http.MethodGet, discordProfileURL, nil)
	if failure != nil {
		return users.DiscordProfile{}, failure
	}
	profileRequest.Header.Set("Authorization", "Bearer "+token.AccessToken)

	var remote struct {
		ID         string  `json:"id"`
		Username   string  `json:"username"`
		GlobalName *string `json:"global_name"`
	}
	if failure := authenticator.doJSON(profileRequest, &remote); failure != nil {
		return users.DiscordProfile{}, fmt.Errorf("profile lookup: %w", failure)
	}
	if remote.ID == "" || remote.Username == "" {
		return users.DiscordProfile{}, fmt.Errorf("discord returned an incomplete profile")
	}

	displayName := remote.Username
	if remote.GlobalName != nil && *remote.GlobalName != "" {
		displayName = *remote.GlobalName
	}
	return users.DiscordProfile{DiscordID: remote.ID, Handle: remote.Username, DisplayName: displayName}, nil
}

func (authenticator *Authenticator) doJSON(request *http.Request, target any) error {
	response, failure := authenticator.client.Do(request)
	if failure != nil {
		return failure
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status %s", response.Status)
	}
	return json.NewDecoder(response.Body).Decode(target)
}
