package missions

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"campaign/internal/apperror"
)

type SqlRepo struct{ db *sql.DB }

func NewSqlRepo(database *sql.DB) *SqlRepo { return &SqlRepo{db: database} }

func (repo *SqlRepo) ListByStatus(ctx context.Context, st Status) ([]Mission, error) {
	rows, err := repo.db.QueryContext(ctx,
		`SELECT id, name, COALESCE(summary, ''), COALESCE(description, ''), status,
                COALESCE(min_players, 0), COALESCE(max_players, 0), COALESCE(rec_level, 0),
                COALESCE(tags, '[]'), COALESCE(rewards, '[]'), COALESCE(pre_requisites, '[]'),
                to_char(started_date, 'YYYY-MM-DD'), to_char(completed_date, 'YYYY-MM-DD')
           FROM missions
          WHERE status = $1
          ORDER BY name`, string(st))
	if err != nil {
		return nil, fmt.Errorf("query missions: %w", err)
	}
	defer rows.Close()

	out := []Mission{} // non-nil so JSON is [] rather than null
	for rows.Next() {
		var m Mission
		if err := rows.Scan(&m.ID, &m.Name, &m.Summary, &m.Description, &m.Status,
			&m.MinPlayers, &m.MaxPlayers, &m.RecLevel,
			&m.Tags, &m.Rewards, &m.PreRequisites, &m.StartedDate, &m.CompletedDate); err != nil {
			return nil, fmt.Errorf("scan mission: %w", err)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (repo *SqlRepo) Create(ctx context.Context, m Mission) (Mission, error) {
	err := repo.db.QueryRowContext(ctx,
		`INSERT INTO missions
                (name, summary, description, status, min_players, max_players, rec_level,
                 tags, rewards, pre_requisites, started_date, completed_date)
         VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
         RETURNING id`, columnValues(m)...).Scan(&m.ID)
	if err != nil {
		return Mission{}, fmt.Errorf("insert mission: %w", err)
	}
	return m, nil
}

// Update leaves missionpoll alone.
func (repo *SqlRepo) Update(ctx context.Context, m Mission) (Mission, error) {
	err := repo.db.QueryRowContext(ctx,
		`UPDATE missions
            SET name = $1, summary = $2, description = $3, status = $4,
                min_players = $5, max_players = $6, rec_level = $7,
                tags = $8, rewards = $9, pre_requisites = $10,
                started_date = $11, completed_date = $12
          WHERE id = $13
         RETURNING id`, append(columnValues(m), m.ID)...).Scan(&m.ID)
	if errors.Is(err, sql.ErrNoRows) {
		return Mission{}, apperror.ErrNotFound
	}
	if err != nil {
		return Mission{}, fmt.Errorf("update mission: %w", err)
	}
	return m, nil
}

// columnValues lists the writable columns in the order Create and Update use.
func columnValues(m Mission) []any {
	return []any{m.Name, m.Summary, m.Description, string(m.Status), m.MinPlayers, m.MaxPlayers, m.RecLevel,
		jsonColumn(m.Tags), jsonColumn(m.Rewards), jsonColumn(m.PreRequisites), m.StartedDate, m.CompletedDate}
}

func jsonColumn(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return "[]"
	}
	return string(raw)
}
