// Package session provides in-memory session storage for exploration.
package session

import (
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/scentra/scentra-server/internal/preference"
)

// ExplorationSession represents an active exploration session.
type ExplorationSession struct {
	ID          string            `json:"id"`
	Preferences preference.Vector `json:"preferences"`
	StepsTaken  int               `json:"steps_taken"`
	MaxSteps    int               `json:"max_steps"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// Store provides thread-safe in-memory session storage.
type Store struct {
	mu       sync.RWMutex
	sessions map[string]*ExplorationSession
	ttl      time.Duration
}

// NewStore creates a new session store with the given TTL.
func NewStore(ttl time.Duration) *Store {
	store := &Store{
		sessions: make(map[string]*ExplorationSession),
		ttl:      ttl,
	}

	// Start cleanup goroutine
	go store.cleanupLoop()

	return store
}

// DefaultStore creates a store with 1 hour TTL.
func DefaultStore() *Store {
	return NewStore(1 * time.Hour)
}

// Create starts a new exploration session.
func (s *Store) Create(maxSteps int) *ExplorationSession {
	s.mu.Lock()
	defer s.mu.Unlock()

	session := &ExplorationSession{
		ID:          uuid.New().String(),
		Preferences: preference.NewVector(),
		StepsTaken:  0,
		MaxSteps:    maxSteps,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	s.sessions[session.ID] = session
	return session
}

// Get retrieves a session by ID.
func (s *Store) Get(id string) (*ExplorationSession, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	session, ok := s.sessions[id]
	if !ok {
		return nil, false
	}

	// Check if expired
	if time.Since(session.UpdatedAt) > s.ttl {
		return nil, false
	}

	return session, true
}

// Update updates a session.
func (s *Store) Update(session *ExplorationSession) {
	s.mu.Lock()
	defer s.mu.Unlock()

	session.UpdatedAt = time.Now()
	s.sessions[session.ID] = session
}

// Delete removes a session.
func (s *Store) Delete(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.sessions, id)
}

// IsComplete checks if the session has reached max steps.
func (es *ExplorationSession) IsComplete() bool {
	return es.StepsTaken >= es.MaxSteps
}

// Progress returns the completion percentage (0.0 to 1.0).
func (es *ExplorationSession) Progress() float64 {
	if es.MaxSteps == 0 {
		return 1.0
	}
	return float64(es.StepsTaken) / float64(es.MaxSteps)
}

// cleanupLoop periodically removes expired sessions.
func (s *Store) cleanupLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	for range ticker.C {
		s.cleanup()
	}
}

func (s *Store) cleanup() {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	for id, session := range s.sessions {
		if now.Sub(session.UpdatedAt) > s.ttl {
			delete(s.sessions, id)
		}
	}
}
