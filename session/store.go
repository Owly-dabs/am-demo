package session

import (
	"sync"

	"whatsapp-ai-bot/ai"
)

// Store holds per-user conversation history keyed by phone number.
type Store struct {
	mu   sync.RWMutex
	data map[string][]ai.Message
}

func NewStore() *Store {
	return &Store{data: make(map[string][]ai.Message)}
}

func (s *Store) Get(phone string) []ai.Message {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data[phone]
}

func (s *Store) Set(phone string, history []ai.Message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[phone] = history
}
