package characters

import (
	"campaign/internal/apperror"
	"campaign/internal/users"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

type SqlRepo struct{ db *sql.DB }

// Get implements [Repository].
func (repo *SqlRepo) Get(requestContext context.Context, characterID int) (Character, error) {
	var (
		character                                  Character
		classLevels, preferredMissions, partyRoles []byte // raw JSONB
	)
	failure := repo.db.QueryRowContext(requestContext,
		`SELECT id, name, character_type, class_levels, preferred_mission_types, roles,
                COALESCE(hometown, ''), COALESCE(starting_town, ''), owner_user_id
           FROM characters
          WHERE id = $1`, characterID,
	).Scan(&character.ID, &character.Name, &character.CharacterType, &classLevels, &preferredMissions, &partyRoles,
		&character.Hometown, &character.StartingTown, &character.OwnerUserID)
	if errors.Is(failure, sql.ErrNoRows) {
		return Character{}, apperror.ErrNotFound
	}
	if failure != nil {
		return Character{}, fmt.Errorf("get character: %w", failure)
	}
	if character.ClassLevels, failure = decodeLevelMap(classLevels); failure != nil {
		return Character{}, fmt.Errorf("decode class_levels (id %d): %w", characterID, failure)
	}
	if character.PreferredMissions, failure = decodeMap(preferredMissions); failure != nil {
		return Character{}, fmt.Errorf("decode preferred_mission_types (id %d): %w", characterID, failure)
	}
	if character.PartyRoles, failure = decodeMap(partyRoles); failure != nil {
		return Character{}, fmt.Errorf("decode roles (id %d): %w", characterID, failure)
	}
	return character, nil
}

// Update implements [Repository].
func (repo *SqlRepo) Update(requestContext context.Context, character Character) (Character, error) {
	panic("unimplemented")
}

func NewSqlRepo(database *sql.DB) *SqlRepo { return &SqlRepo{db: database} }

func (repository *SqlRepo) Create(requestContext context.Context, character Character) (Character, error) {
	classLevels, failure := encodeObject(character.ClassLevels)
	if failure != nil {
		return Character{}, fmt.Errorf("encode class levels: %w", failure)
	}
	preferredMissions, failure := encodeObject(character.PreferredMissions)
	if failure != nil {
		return Character{}, fmt.Errorf("encode preferred missions: %w", failure)
	}
	partyRoles, failure := encodeObject(character.PartyRoles)
	if failure != nil {
		return Character{}, fmt.Errorf("encode party roles: %w", failure)
	}

	failure = repository.db.QueryRowContext(requestContext,
		`INSERT INTO characters
                (name, character_type, class_levels, preferred_mission_types,
                 roles, hometown, starting_town, owner_user_id)
         VALUES ($1, $2, $3::jsonb, $4::jsonb, $5::jsonb, $6, $7, $8)
         RETURNING id`,
		character.Name, string(character.CharacterType), classLevels, preferredMissions,
		partyRoles, character.Hometown, character.StartingTown, character.OwnerUserID,
	).Scan(&character.ID)
	if failure != nil {
		return Character{}, fmt.Errorf("insert character: %w", failure)
	}
	return character, nil
}

// Update edits a character's details. Ownership never changes here; use Transfer.
func (service *Service) Update(requestContext context.Context, actor users.User, characterID int, draft Character) (Character, error) {
	existing, failure := service.repository.Get(requestContext, characterID)
	if failure != nil {
		return Character{}, failure
	}
	if !canModify(actor, existing) {
		return Character{}, apperror.ErrForbidden
	}
	draft.ID = existing.ID
	draft.OwnerUserID = existing.OwnerUserID
	if failure := draft.validate(); failure != nil {
		return Character{}, failure
	}
	return service.repository.Update(requestContext, draft)
}

func (service *Service) Transfer(requestContext context.Context, actor users.User, characterID int, newOwnerID int) (Character, error) {
	existing, failure := service.repository.Get(requestContext, characterID)
	if failure != nil {
		return Character{}, failure
	}
	if !canModify(actor, existing) {
		return Character{}, apperror.ErrForbidden
	}
	if failure := service.requireUser(requestContext, newOwnerID); failure != nil {
		return Character{}, failure
	}
	existing.OwnerUserID = &newOwnerID
	return service.repository.Update(requestContext, existing)
}

// encodeObject marshals a map to a JSON object string. A nil map becomes "{}"
// instead of "null", which matters for NOT NULL JSONB columns.
func encodeObject(value any) (string, error) {
	encoded, failure := json.Marshal(value)
	if failure != nil {
		return "", failure
	}
	if string(encoded) == "null" {
		return "{}", nil
	}
	return string(encoded), nil
}
