package v2

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

var ErrLockAlreadyHeld = errors.New("lock already held by another user")

// BlockLock prevents concurrent edits of the same block
type BlockLock struct {
	LockID      string    `gorm:"primaryKey"`
	ExecutionID string    `gorm:"index:idx_execution_block"`
	BlockID     string    `gorm:"index:idx_execution_block"`
	UserID      string    `gorm:"not null"`
	LockedBy    string    `gorm:"not null"`
	ExpiresAt   time.Time `gorm:"not null"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
}

// TableName overrides the table name
func (BlockLock) TableName() string {
	return "block_locks"
}

type BlockLockRepository struct {
	db *gorm.DB
}

func NewBlockLockRepository(db *gorm.DB) *BlockLockRepository {
	return &BlockLockRepository{db: db}
}

func (r *BlockLockRepository) AcquireLock(executionID, blockID, userID, userName string, duration time.Duration) (*BlockLock, error) {
	// Check if already locked
	var existing BlockLock
	err := r.db.Where("execution_id = ? AND block_id = ?", executionID, blockID).First(&existing).Error
	if err == nil {
		if existing.ExpiresAt.After(time.Now()) && existing.UserID != userID {
			return nil, ErrLockAlreadyHeld
		}
		// Overwrite if expired or same user
		existing.UserID = userID
		existing.LockedBy = userName
		existing.ExpiresAt = time.Now().Add(duration)
		return &existing, r.db.Save(&existing).Error
	}

	lock := &BlockLock{
		LockID:      time.Now().Format("20060102150405"), // Simple ID
		ExecutionID: executionID,
		BlockID:     blockID,
		UserID:      userID,
		LockedBy:    userName,
		ExpiresAt:   time.Now().Add(duration),
	}
	return lock, r.db.Create(lock).Error
}

func (r *BlockLockRepository) ReleaseLock(executionID, blockID, userID string) error {
	return r.db.Where("execution_id = ? AND block_id = ? AND user_id = ?", executionID, blockID, userID).Delete(&BlockLock{}).Error
}

func (r *BlockLockRepository) GetLock(executionID, blockID string) (*BlockLock, error) {
	var lock BlockLock
	err := r.db.Where("execution_id = ? AND block_id = ?", executionID, blockID).First(&lock).Error
	if err != nil {
		return nil, err
	}
	return &lock, nil
}

func (r *BlockLockRepository) GetAllLocksForExecution(executionID string) ([]BlockLock, error) {
	var locks []BlockLock
	err := r.db.Where("execution_id = ?", executionID).Find(&locks).Error
	return locks, err
}

func (r *BlockLockRepository) CleanupExpiredLocks(executionID string) error {
	return r.db.Where("execution_id = ? AND expires_at < ?", executionID, time.Now()).Delete(&BlockLock{}).Error
}
