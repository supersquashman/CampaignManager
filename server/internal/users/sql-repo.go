package users

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"campaign/internal/apperror"
)

type SqlRepo struct{ db *sql.DB }

func NewSqlRepo(database *sql.DB) *SqlRepo { return &SqlRepo{db: database} }

const userColumns = `id, discord_id, handle, COALESCE(display_name, handle),
                COALESCE(is_admin, false), COALESCE(created_at, now())`

// scanUser reads userColumns from either *sql.Row or *sql.Rows.
func scanUser(row interface{ Scan(...any) error }) (User, error) {
	var user User
	failure := row.Scan(&user.ID, &user.DiscordID, &user.Handle, &user.DisplayName, &user.IsAdmin, &user.CreatedAt)
	if errors.Is(failure, sql.ErrNoRows) {
		return User{}, apperror.ErrNotFound
	}
	if failure != nil {
		return User{}, fmt.Errorf("scan user: %w", failure)
	}
	return user, nil
}

func (repo *SqlRepo) Get(requestContext context.Context, userID int) (User, error) {
	return scanUser(repo.db.QueryRowContext(requestContext,
		`SELECT `+userColumns+` FROM users WHERE id = $1`, userID))
}

func (repo *SqlRepo) List(requestContext context.Context) ([]User, error) {
	rows, failure := repo.db.QueryContext(requestContext, `SELECT `+userColumns+` FROM users`)
	if failure != nil {
		return nil, fmt.Errorf("query users: %w", failure)
	}
	defer rows.Close()

	items := []User{}
	for rows.Next() {
		user, failure := scanUser(rows)
		if failure != nil {
			return nil, failure
		}
		items = append(items, user)
	}
	return items, rows.Err()
}

// UpsertFromDiscord never touches is_admin on existing users.
// Update-then-insert avoids relying on a unique constraint on discord_id.
func (repo *SqlRepo) UpsertFromDiscord(requestContext context.Context, profile DiscordProfile) (User, error) {
	user, failure := scanUser(repo.db.QueryRowContext(requestContext,
		`UPDATE users SET handle = $2, display_name = $3
          WHERE discord_id = $1
         RETURNING `+userColumns, profile.DiscordID, profile.Handle, profile.DisplayName))
	if !errors.Is(failure, apperror.ErrNotFound) {
		return user, failure
	}
	return scanUser(repo.db.QueryRowContext(requestContext,
		`INSERT INTO users (discord_id, handle, display_name, is_admin, created_at)
         VALUES ($1, $2, $3, false, now())
         RETURNING `+userColumns, profile.DiscordID, profile.Handle, profile.DisplayName))
}
