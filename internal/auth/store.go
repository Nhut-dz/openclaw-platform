package auth

// TODO: Replace with PostgreSQL implementation backed by database/sql
// and a proper migration tool.

import (
	"errors"
	"sync"
)

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")
)

// UserStore defines the interface for user persistence.
type UserStore interface {
	CreateUser(user *User) error
	GetUserByID(id string) (*User, error)
	GetUserByUsername(username string) (*User, error)
	GetUserByEmail(email string) (*User, error)
}

// MemoryStore is an in-memory implementation of UserStore.
// It is safe for concurrent use.
type MemoryStore struct {
	mu    sync.RWMutex
	users map[string]*User // keyed by ID
}

// NewMemoryStore creates a new empty in-memory user store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		users: make(map[string]*User),
	}
}

// CreateUser adds a user to the store. It returns an error if the
// username or email is already taken.
func (s *MemoryStore) CreateUser(user *User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, u := range s.users {
		if u.Username == user.Username {
			return ErrUserAlreadyExists
		}
		if u.Email == user.Email {
			return ErrUserAlreadyExists
		}
	}

	s.users[user.ID] = user
	return nil
}

// GetUserByID retrieves a user by their unique ID.
func (s *MemoryStore) GetUserByID(id string) (*User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.users[id]
	if !ok {
		return nil, ErrUserNotFound
	}
	return user, nil
}

// GetUserByUsername retrieves a user by their username.
func (s *MemoryStore) GetUserByUsername(username string) (*User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, u := range s.users {
		if u.Username == username {
			return u, nil
		}
	}
	return nil, ErrUserNotFound
}

// GetUserByEmail retrieves a user by their email address.
func (s *MemoryStore) GetUserByEmail(email string) (*User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, u := range s.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, ErrUserNotFound
}
