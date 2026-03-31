package models

import (
	"database/sql"
	"time"
)

// ActivityLog records user actions in the portal.
type ActivityLog struct {
	ID        int64
	UserID    int64
	Username  string
	Action    string
	Details   string
	IPAddress string
	CreatedAt time.Time
}

// ActivityStore handles activity_log database operations.
type ActivityStore struct {
	DB *sql.DB
}

// Log inserts an activity record.
func (s *ActivityStore) Log(userID int64, username, action, details, ip string) error {
	_, err := s.DB.Exec(
		`INSERT INTO activity_log (user_id, username, action, details, ip_address, created_at)
		 VALUES (?, ?, ?, ?, ?, NOW())`,
		userID, username, action, details, ip)
	return err
}

// List returns the most recent activity log entries (newest first), limited to n rows.
func (s *ActivityStore) List(limit int) ([]*ActivityLog, error) {
	rows, err := s.DB.Query(
		`SELECT id, user_id, username, action, details, ip_address, created_at
		 FROM activity_log ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var logs []*ActivityLog
	for rows.Next() {
		l := &ActivityLog{}
		if err := rows.Scan(&l.ID, &l.UserID, &l.Username, &l.Action,
			&l.Details, &l.IPAddress, &l.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, rows.Err()
}
