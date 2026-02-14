package v2

import (
	"time"
)

// Session represents an active V2 planning session
type Session struct {
	ExecutionID   string    `gorm:"primaryKey"`
	BlueprintID   string    `gorm:"index"`
	BlueprintBlob []byte    `gorm:"type:blob"`
	ContextBlob   []byte    `gorm:"type:blob"`
	CreatedAt     time.Time `gorm:"autoCreateTime"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime"`
}

// TableName overrides the table name
func (Session) TableName() string {
	return "v2_sessions"
}

// SessionUser represents a user associated with a planning session (multi-user collaboration)
type SessionUser struct {
	ID          uint      `gorm:"primaryKey;autoIncrement"`
	ExecutionID string    `gorm:"index"`
	UserID      string    `gorm:"index"`
	Role        string    `gorm:"default:'participant'"` // owner, participant
	JoinedAt    time.Time `gorm:"autoCreateTime"`
}

// TableName overrides the table name
func (SessionUser) TableName() string {
	return "v2_session_users"
}
