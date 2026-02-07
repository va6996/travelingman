package v2

import (
	"time"

	"gorm.io/gorm"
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
