package users

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"campaign/internal/apperror"
)

type Repository interface {
	Get(requestContext context.Context, userID int) (User, error)
	List(requestContext context.Context) ([]User, error)
	// UpsertFromDiscord creates the user on first login, otherwise refreshes handle and display name.
	UpsertFromDiscord(requestContext context.Context, profile DiscordProfile) (User, error)
}

type Service struct{ repository Repository }

func NewService(repository Repository) *Service { return &Service{repository: repository} }

func (service *Service) Get(requestContext context.Context, userID int) (User, error) {
	return service.repository.Get(requestContext, userID)
}

func (service *Service) Exists(requestContext context.Context, userID int) (bool, error) {
	_, failure := service.repository.Get(requestContext, userID)
	if errors.Is(failure, apperror.ErrNotFound) {
		return false, nil
	}
	return failure == nil, failure
}

func (service *Service) UpsertFromDiscord(requestContext context.Context, profile DiscordProfile) (User, error) {
	return service.repository.UpsertFromDiscord(requestContext, profile)
}

func (service *Service) Summaries(requestContext context.Context) ([]Summary, error) {
	all, failure := service.repository.List(requestContext)
	if failure != nil {
		return nil, failure
	}
	summaries := make([]Summary, 0, len(all))
	for _, user := range all {
		summaries = append(summaries, Summary{ID: user.ID, Handle: user.Handle, DisplayName: user.DisplayName})
	}
	sort.Slice(summaries, func(first, second int) bool { return summaries[first].Handle < summaries[second].Handle })
	return summaries, nil
}

// MemoryRepo is an in-memory implementation for development (users vanish on restart).
type MemoryRepo struct {
	lock           sync.Mutex
	nextID         int
	bootstrapAdmin string
	items          []User
}

func NewMemoryRepo(bootstrapAdminDiscordID string) *MemoryRepo {
	return &MemoryRepo{nextID: 1, bootstrapAdmin: bootstrapAdminDiscordID}
}

func (memory *MemoryRepo) Get(_ context.Context, userID int) (User, error) {
	memory.lock.Lock()
	defer memory.lock.Unlock()
	for _, item := range memory.items {
		if item.ID == userID {
			return item, nil
		}
	}
	return User{}, apperror.ErrNotFound
}

func (memory *MemoryRepo) List(_ context.Context) ([]User, error) {
	memory.lock.Lock()
	defer memory.lock.Unlock()
	return append([]User{}, memory.items...), nil
}

func (memory *MemoryRepo) UpsertFromDiscord(_ context.Context, profile DiscordProfile) (User, error) {
	memory.lock.Lock()
	defer memory.lock.Unlock()
	for position := range memory.items {
		if memory.items[position].DiscordID == profile.DiscordID {
			memory.items[position].Handle = profile.Handle
			memory.items[position].DisplayName = profile.DisplayName
			return memory.items[position], nil
		}
	}
	created := User{
		ID:          memory.nextID,
		DiscordID:   profile.DiscordID,
		Handle:      profile.Handle,
		DisplayName: profile.DisplayName,
		IsAdmin:     memory.bootstrapAdmin != "" && profile.DiscordID == memory.bootstrapAdmin,
		CreatedAt:   time.Now(),
	}
	memory.nextID++
	memory.items = append(memory.items, created)
	return created, nil
}
