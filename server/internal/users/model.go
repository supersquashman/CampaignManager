package users

import "time"

type User struct {
	ID          int       `json:"id"`
	DiscordID   string    `json:"discord_id"` // Discord snowflake; kept as text (exceeds JS safe integers)
	Handle      string    `json:"handle"`     // Discord username
	DisplayName string    `json:"display_name"`
	IsAdmin     bool      `json:"is_admin"`
	CreatedAt   time.Time `json:"created_at"`
}

// Summary is the public view other players see (e.g. in the transfer dropdown).
type Summary struct {
	ID          int    `json:"id"`
	Handle      string `json:"handle"`
	DisplayName string `json:"display_name"`
}

// DiscordProfile is what we learn from Discord at login.
type DiscordProfile struct {
	DiscordID   string
	Handle      string
	DisplayName string
}
