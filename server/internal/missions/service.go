package missions

import (
	"campaign/internal/apperror"
	"campaign/internal/users"
	"context"
	"sync"
)

// Repository is implemented by SqlRepo (and MemoryRepo for testing).
type Repository interface {
	ListByStatus(ctx context.Context, s Status) ([]Mission, error)
	Create(ctx context.Context, m Mission) (Mission, error)
	Update(ctx context.Context, m Mission) (Mission, error)
}

type Service struct{ repo Repository }

func NewService(r Repository) *Service { return &Service{repo: r} }

func (s *Service) List(ctx context.Context, st Status) ([]Mission, error) {
	return s.repo.ListByStatus(ctx, st)
}

// MemoryRepo is a seeded in-memory implementation for development.
type MemoryRepo struct {
	mu    sync.RWMutex
	items []Mission
}

// Create is admin-only.
func (s *Service) Create(ctx context.Context, actor users.User, m Mission) (Mission, error) {
	if !actor.IsAdmin {
		return Mission{}, apperror.ErrForbidden
	}
	if err := m.validate(); err != nil {
		return Mission{}, err
	}
	return s.repo.Create(ctx, m)
}

// Update is admin-only and replaces every editable field.
func (s *Service) Update(ctx context.Context, actor users.User, m Mission) (Mission, error) {
	if !actor.IsAdmin {
		return Mission{}, apperror.ErrForbidden
	}
	if err := m.validate(); err != nil {
		return Mission{}, err
	}
	return s.repo.Update(ctx, m)
}

func NewMemoryRepo() *MemoryRepo {
	return &MemoryRepo{items: []Mission{
		{ID: 1, Name: "The Salt Road Ambush", Summary: "Escort the caravan through the pass.", Status: Open},
		{ID: 2, Name: "Ledger of Ash", Summary: "Recover the stolen guild ledger.", Status: Open},
		{ID: 3, Name: "A Quiet Harbor", Summary: "Dock workers' strike resolved.", Status: Completed},
	}}
}

func (m *MemoryRepo) ListByStatus(_ context.Context, st Status) ([]Mission, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := []Mission{} // non-nil so JSON is [] rather than null
	for _, it := range m.items {
		if it.Status == st {
			out = append(out, it)
		}
	}
	return out, nil
}

func (m *MemoryRepo) Create(_ context.Context, mission Mission) (Mission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	mission.ID = len(m.items) + 1
	m.items = append(m.items, mission)
	return mission, nil
}

func (m *MemoryRepo) Update(_ context.Context, mission Mission) (Mission, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.items {
		if m.items[i].ID == mission.ID {
			m.items[i] = mission
			return mission, nil
		}
	}
	return Mission{}, apperror.ErrNotFound
}
