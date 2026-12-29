package config

import "os"

type Config struct {
	Addr string

	// Discord OAuth2 application (https://discord.com/developers/applications).
	DiscordClientID     string
	DiscordClientSecret string
	DiscordRedirectURL  string // must exactly match a redirect registered in the Discord app

	// Dev convenience for the in-memory user store only: this Discord ID is made
	// an admin the first time it logs in. With SQL, set users.is_admin directly.
	// BootstrapAdminDiscordID string
}

func Load() Config {
	return Config{
		Addr:                env("ADDR", ":8080"),
		DiscordClientID:     env("DISCORD_CLIENT_ID", ""),
		DiscordClientSecret: env("DISCORD_CLIENT_SECRET", ""),
		DiscordRedirectURL:  env("DISCORD_REDIRECT_URL", "http://localhost:5173/auth/discord/callback"),
		// BootstrapAdminDiscordID: env("BOOTSTRAP_ADMIN_DISCORD_ID", ""),
	}
}

func GetVal(key string) string {
	return env(key, "not found")
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
