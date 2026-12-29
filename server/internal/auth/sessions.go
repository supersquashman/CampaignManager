package auth

import (
	"crypto/rand"
	"encoding/base64"
	"sync"
	"time"
)

const sessionLifetime = 30 * 24 * time.Hour

type SessionStore interface {
	Create(userID int) (token string, failure error)
	Lookup(token string) (userID int, found bool)
	Delete(token string)
}

func randomToken() (string, error) {
	buffer := make([]byte, 32)
	if _, failure := rand.Read(buffer); failure != nil {
		return "", failure
	}
	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

type session struct {
	userID  int
	expires time.Time
}

// MemorySessions keeps sessions in process memory (everyone is logged out on restart).
type MemorySessions struct {
	lock  sync.Mutex
	items map[string]session
}

func NewMemorySessions() *MemorySessions { return &MemorySessions{items: map[string]session{}} }

func (memory *MemorySessions) Create(userID int) (string, error) {
	token, failure := randomToken()
	if failure != nil {
		return "", failure
	}
	memory.lock.Lock()
	defer memory.lock.Unlock()
	memory.items[token] = session{userID: userID, expires: time.Now().Add(sessionLifetime)}
	return token, nil
}

func (memory *MemorySessions) Lookup(token string) (int, bool) {
	memory.lock.Lock()
	defer memory.lock.Unlock()
	found, exists := memory.items[token]
	if !exists {
		return 0, false
	}
	if time.Now().After(found.expires) {
		delete(memory.items, token)
		return 0, false
	}
	return found.userID, true
}

func (memory *MemorySessions) Delete(token string) {
	memory.lock.Lock()
	defer memory.lock.Unlock()
	delete(memory.items, token)
}
