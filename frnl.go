package frnlgo

import "sync"

// Listener receives state snapshots on mutation.
type Listener func(snapshot map[string]any)

// StateStore provides an observable semantic UI state container.
type StateStore struct {
	mu        sync.RWMutex
	state     map[string]any
	listeners []Listener
}

// NewStateStore creates a new StateStore.
func NewStateStore() *StateStore {
	return &StateStore{state: make(map[string]any)}
}

// Set updates a key and notifies subscribers.
func (s *StateStore) Set(key string, value any) {
	s.mu.Lock()
	s.state[key] = value
	snap := make(map[string]any, len(s.state))
	for k, v := range s.state {
		snap[k] = v
	}
	listeners := append([]Listener(nil), s.listeners...)
	s.mu.Unlock()

	for _, l := range listeners {
		l(snap)
	}
}

// Get retrieves a value by key.
func (s *StateStore) Get(key string) (any, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.state[key]
	return v, ok
}

// Subscribe registers a state change listener.
func (s *StateStore) Subscribe(l Listener) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.listeners = append(s.listeners, l)
}
