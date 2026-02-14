package v2

import (
	"gorm.io/gorm"
)

// SessionRepository handles session database operations
type SessionRepository struct {
	db *gorm.DB
}

// NewSessionRepository creates a new session repository
func NewSessionRepository(db *gorm.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

// GetByExecutionID retrieves a session by execution ID
func (r *SessionRepository) GetByExecutionID(executionID string) (*Session, error) {
	var session Session
	if err := r.db.First(&session, "execution_id = ?", executionID).Error; err != nil {
		return nil, err
	}
	return &session, nil
}

// Create creates a new session
func (r *SessionRepository) Create(session *Session) error {
	return r.db.Create(session).Error
}

// Update updates a session
func (r *SessionRepository) Update(session *Session) error {
	return r.db.Save(session).Error
}

// Delete deletes a session
func (r *SessionRepository) Delete(executionID string) error {
	return r.db.Delete(&Session{}, "execution_id = ?", executionID).Error
}
