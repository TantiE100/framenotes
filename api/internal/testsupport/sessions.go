package testsupport

import (
	"bytes"
	"context"
	"sync"
	"time"
)

type storedSession struct {
	tokenHash []byte
	editorID  int64
	expiresAt time.Time
	revoked   bool
}

type Sessions struct {
	Failures
	mu       sync.Mutex
	sessions []*storedSession
}

func NewSessions() *Sessions {
	return &Sessions{}
}

func (s *Sessions) Create(_ context.Context, tokenHash []byte, editorID int64, expiresAt time.Time) error {
	if err := s.check("Create"); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions = append(s.sessions, &storedSession{tokenHash: tokenHash, editorID: editorID, expiresAt: expiresAt})
	return nil
}

func (s *Sessions) Find(_ context.Context, tokenHash []byte) (int64, bool, error) {
	if err := s.check("Find"); err != nil {
		return 0, false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, session := range s.sessions {
		if bytes.Equal(session.tokenHash, tokenHash) && !session.revoked && session.expiresAt.After(time.Now()) {
			return session.editorID, true, nil
		}
	}
	return 0, false, nil
}

func (s *Sessions) Revoke(_ context.Context, tokenHash []byte) error {
	if err := s.check("Revoke"); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, session := range s.sessions {
		if bytes.Equal(session.tokenHash, tokenHash) {
			session.revoked = true
		}
	}
	return nil
}

func (s *Sessions) Active(editorID int64) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	active := 0
	for _, session := range s.sessions {
		if session.editorID == editorID && !session.revoked {
			active++
		}
	}
	return active
}
