package models

import (
	"database/sql"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// User represents a portal user.
type User struct {
	ID           int64
	Username     string
	Email        string
	PasswordHash string
	Role         string // "admin" or "user"
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// UserStore handles user database operations.
type UserStore struct {
	DB *sql.DB
}

// GetByUsername returns the user with the given username.
func (s *UserStore) GetByUsername(username string) (*User, error) {
	u := &User{}
	row := s.DB.QueryRow(
		`SELECT id, username, email, password_hash, role, is_active, created_at, updated_at
		 FROM users WHERE username = ?`, username)
	return u, row.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash,
		&u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
}

// GetByID returns the user with the given ID.
func (s *UserStore) GetByID(id int64) (*User, error) {
	u := &User{}
	row := s.DB.QueryRow(
		`SELECT id, username, email, password_hash, role, is_active, created_at, updated_at
		 FROM users WHERE id = ?`, id)
	return u, row.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash,
		&u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
}

// List returns all users ordered by username.
func (s *UserStore) List() ([]*User, error) {
	rows, err := s.DB.Query(
		`SELECT id, username, email, password_hash, role, is_active, created_at, updated_at
		 FROM users ORDER BY username`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []*User
	for rows.Next() {
		u := &User{}
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash,
			&u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// Create inserts a new user and returns the inserted ID.
func (s *UserStore) Create(username, email, plainPassword, role string, isActive bool) (int64, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}
	res, err := s.DB.Exec(
		`INSERT INTO users (username, email, password_hash, role, is_active, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, NOW(), NOW())`,
		username, email, string(hash), role, isActive)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// Update modifies username, email, role, and is_active for a user.
func (s *UserStore) Update(id int64, username, email, role string, isActive bool) error {
	_, err := s.DB.Exec(
		`UPDATE users SET username=?, email=?, role=?, is_active=?, updated_at=NOW() WHERE id=?`,
		username, email, role, isActive, id)
	return err
}

// UpdatePassword changes the hashed password for a user.
func (s *UserStore) UpdatePassword(id int64, plainPassword string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = s.DB.Exec(`UPDATE users SET password_hash=?, updated_at=NOW() WHERE id=?`, string(hash), id)
	return err
}

// Delete removes a user by ID.
func (s *UserStore) Delete(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM users WHERE id=?`, id)
	return err
}

// CheckPassword returns true when plainPassword matches the stored hash.
func (u *User) CheckPassword(plainPassword string) bool {
	return bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(plainPassword)) == nil
}

// IsAdmin returns true for admin role.
func (u *User) IsAdmin() bool {
	return u.Role == "admin"
}
