package models

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"time"
)

// Session represents an authenticated user session stored in MySQL.
type Session struct {
	ID           int64
	SessionID    string
	UserID       int64
	CreatedAt    time.Time
	LastActivity time.Time
	ExpiresAt    time.Time
	IPAddress    string
	UserAgent    string
}

// SessionStore handles session database operations.
type SessionStore struct {
	DB      *sql.DB
	Timeout time.Duration
}

// NewSessionID generates a cryptographically random session ID.
func NewSessionID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// Create inserts a new session and returns the session ID.
func (s *SessionStore) Create(userID int64, ip, userAgent string) (string, error) {
	sid, err := NewSessionID()
	if err != nil {
		return "", err
	}
	now := time.Now()
	expires := now.Add(s.Timeout)
	_, err = s.DB.Exec(
		`INSERT INTO sessions (session_id, user_id, created_at, last_activity, expires_at, ip_address, user_agent)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		sid, userID, now, now, expires, ip, userAgent)
	if err != nil {
		return "", err
	}
	return sid, nil
}

// GetValid returns an active, non-expired session by session ID.
func (s *SessionStore) GetValid(sessionID string) (*Session, error) {
	sess := &Session{}
	row := s.DB.QueryRow(
		`SELECT id, session_id, user_id, created_at, last_activity, expires_at, ip_address, user_agent
		 FROM sessions WHERE session_id = ? AND expires_at > NOW()`, sessionID)
	return sess, row.Scan(&sess.ID, &sess.SessionID, &sess.UserID,
		&sess.CreatedAt, &sess.LastActivity, &sess.ExpiresAt,
		&sess.IPAddress, &sess.UserAgent)
}

// Touch updates last_activity and extends expires_at for a session.
func (s *SessionStore) Touch(sessionID string) error {
	now := time.Now()
	expires := now.Add(s.Timeout)
	_, err := s.DB.Exec(
		`UPDATE sessions SET last_activity=?, expires_at=? WHERE session_id=?`,
		now, expires, sessionID)
	return err
}

// Delete removes a session (logout).
func (s *SessionStore) Delete(sessionID string) error {
	_, err := s.DB.Exec(`DELETE FROM sessions WHERE session_id=?`, sessionID)
	return err
}

// DeleteExpired purges all expired sessions.
func (s *SessionStore) DeleteExpired() error {
	_, err := s.DB.Exec(`DELETE FROM sessions WHERE expires_at <= NOW()`)
	return err
}
