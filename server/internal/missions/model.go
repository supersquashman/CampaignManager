package missions

import (
	"encoding/json"
	"strings"
	"time"

	"campaign/internal/validation"
)

type Status string

const (
	Open       Status = "open"
	Completed  Status = "completed"
	InProgress Status = "in-progress"
)

func ParseStatus(s string) (Status, bool) {
	switch st := Status(s); st {
	case Open, Completed, InProgress:
		return st, true
	}
	return "", false
}

type Mission struct {
	// old segment start
	// ID      int    `json:"id"`
	// Title   string `json:"title"`
	// Summary string `json:"summary"`
	// Status  Status `json:"status"`
	// old segment end

	ID            int             `json:"id"`
	Name          string          `json:"name"`
	Summary       string          `json:"summary"`
	Description   string          `json:"description"`
	Status        Status          `json:"status"`
	MinPlayers    int             `json:"min_players"`
	MaxPlayers    int             `json:"max_players"`
	RecLevel      int             `json:"rec_level"`
	Tags          json.RawMessage `json:"tags"`
	Rewards       json.RawMessage `json:"rewards"`
	PreRequisites json.RawMessage `json:"pre_requisites"`
	StartedDate   *string         `json:"started_date"` // YYYY-MM-DD, nil = not started
	CompletedDate *string         `json:"completed_date"`
}

// validate trims input in place and reports per-field problems.
func (mission *Mission) validate() error {
	problems := validation.Problems{}

	mission.Name = strings.TrimSpace(mission.Name)
	if mission.Name == "" {
		problems["name"] = "Name is required."
	}
	if _, ok := ParseStatus(string(mission.Status)); !ok {
		problems["status"] = "Choose open, in-progress or completed."
	}
	if mission.MinPlayers < 1 {
		problems["min_players"] = "Must be 1 or more."
	}
	if mission.MaxPlayers < mission.MinPlayers {
		problems["max_players"] = "Must be at least the minimum."
	}
	if mission.RecLevel < 1 {
		problems["rec_level"] = "Must be 1 or more."
	}
	for field, date := range map[string]*string{"started_date": mission.StartedDate, "completed_date": mission.CompletedDate} {
		if date == nil {
			continue
		}
		if _, err := time.Parse(time.DateOnly, *date); err != nil {
			problems[field] = "Use a YYYY-MM-DD date."
		}
	}

	if len(problems) > 0 {
		return problems
	}
	return nil
}
