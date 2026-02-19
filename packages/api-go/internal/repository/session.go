package repository

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type SessionRepository struct {
	db *sql.DB
}

func NewSessionRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(userId, token string, expiresAt time.Time) error {
	id := uuid.New().String()
	now := time.Now()

	query := `
		INSERT INTO sessions (id, user_id, token, expires_at, created_at)
		VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.db.Exec(query, id, userId, token, expiresAt, now)
	return err
}

func (r *SessionRepository) FindByToken(token string) (string, error) {
	query := `
		SELECT user_id
		FROM sessions
		WHERE token = $1 AND expires_at > $2
	`

	var userId string
	err := r.db.QueryRow(query, token, time.Now()).Scan(&userId)

	if err == sql.ErrNoRows {
		return "", nil
	}

	return userId, err
}

func (r *SessionRepository) DeleteByToken(token string) error {
	query := `DELETE FROM sessions WHERE token = $1`
	_, err := r.db.Exec(query, token)
	return err
}

func (r *SessionRepository) DeleteByUserId(userId string) error {
	query := `DELETE FROM sessions WHERE user_id = $1`
	_, err := r.db.Exec(query, userId)
	return err
}

func (r *SessionRepository) DeleteExpired() error {
	query := `DELETE FROM sessions WHERE expires_at <= $1`
	_, err := r.db.Exec(query, time.Now())
	return err
}
