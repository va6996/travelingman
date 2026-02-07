package v2

import (
	"time"

	"gorm.io/gorm"
)

// UserLastSeen tracks the last version a user viewed in a session
type UserLastSeen struct {
	ID          uint      `gorm:"primaryKey"`
	ExecutionID string    `gorm:"index:idx_execution_user"`
	UserID      string    `gorm:"index:idx_execution_user"`
	VersionID   string    `gorm:"not null"`
	SeenAt      time.Time `gorm:"autoCreateTime"`
}

// TableName overrides the table name
func (UserLastSeen) TableName() string {
	return "user_last_seen_versions"
}

type UserLastSeenRepository struct {
	db *gorm.DB
}

func NewUserLastSeenRepository(db *gorm.DB) *UserLastSeenRepository {
	return &UserLastSeenRepository{db: db}
}

func (r *UserLastSeenRepository) MarkAsSeen(executionID, userID, versionID string) error {
	var record UserLastSeen
	err := r.db.Where("execution_id = ? AND user_id = ?", executionID, userID).First(&record).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			record = UserLastSeen{
				ExecutionID: executionID,
				UserID:      userID,
				VersionID:   versionID,
			}
			return r.db.Create(&record).Error
		}
		return err
	}
	record.VersionID = versionID
	record.SeenAt = time.Now()
	return r.db.Save(&record).Error
}

func (r *UserLastSeenRepository) GetLastSeenVersion(executionID, userID string) (string, error) {
	var record UserLastSeen
	err := r.db.Where("execution_id = ? AND user_id = ?", executionID, userID).First(&record).Error
	if err != nil {
		return "", err
	}
	return record.VersionID, nil
}
