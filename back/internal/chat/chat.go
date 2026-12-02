package chat

import (
	"sync"
)

type Message struct {
	ID     string `json:"id"`
	Text   string `json:"text"`
	Author string `json:"author,omitempty"`
}

type Service struct {
	mu       sync.RWMutex
	messages map[string][]Message
}

func New() *Service {
	return &Service{messages: map[string][]Message{
		"general": {
			{ID: "1", Text: "Welcome to the local chat workspace", Author: "System"},
		},
	}}
}

func (s *Service) Messages(roomID string) []Message {
	s.mu.RLock()
	defer s.mu.RUnlock()
	messages := s.messages[roomID]
	if len(messages) == 0 {
		return []Message{}
	}
	result := make([]Message, len(messages))
	copy(result, messages)
	return result
}
