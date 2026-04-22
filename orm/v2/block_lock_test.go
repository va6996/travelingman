package v2

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupBlockLockTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)

	err = db.AutoMigrate(&BlockLock{})
	require.NoError(t, err)

	return db
}

func TestBlockLock_TableName(t *testing.T) {
	bl := BlockLock{}
	assert.Equal(t, "block_locks", bl.TableName())
}

func TestNewBlockLockRepository(t *testing.T) {
	db := setupBlockLockTestDB(t)
	repo := NewBlockLockRepository(db)
	assert.NotNil(t, repo)
	assert.NotNil(t, repo.db)
}

func TestBlockLockRepository_AcquireLock(t *testing.T) {
	tests := []struct {
		name        string
		setup       func(*gorm.DB)
		executionID string
		blockID     string
		userID      string
		userName    string
		duration    time.Duration
		wantErr     error
		wantLock    bool
	}{
		{
			name:        "acquire new lock successfully",
			setup:       func(db *gorm.DB) {},
			executionID: "exec-1",
			blockID:     "block-1",
			userID:      "user-1",
			userName:    "John Doe",
			duration:    5 * time.Minute,
			wantErr:     nil,
			wantLock:    true,
		},
		{
			name: "acquire lock when existing lock is expired",
			setup: func(db *gorm.DB) {
				lock := &BlockLock{
					LockID:      "old-lock",
					ExecutionID: "exec-2",
					BlockID:     "block-2",
					UserID:      "user-old",
					LockedBy:    "Old User",
					ExpiresAt:   time.Now().Add(-1 * time.Hour),
				}
				db.Create(lock)
			},
			executionID: "exec-2",
			blockID:     "block-2",
			userID:      "user-new",
			userName:    "New User",
			duration:    5 * time.Minute,
			wantErr:     nil,
			wantLock:    true,
		},
		{
			name: "same user re-acquires lock",
			setup: func(db *gorm.DB) {
				lock := &BlockLock{
					LockID:      "same-user-lock",
					ExecutionID: "exec-3",
					BlockID:     "block-3",
					UserID:      "user-same",
					LockedBy:    "Same User",
					ExpiresAt:   time.Now().Add(1 * time.Hour),
				}
				db.Create(lock)
			},
			executionID: "exec-3",
			blockID:     "block-3",
			userID:      "user-same",
			userName:    "Same User Updated",
			duration:    10 * time.Minute,
			wantErr:     nil,
			wantLock:    true,
		},
		{
			name: "different user cannot acquire active lock",
			setup: func(db *gorm.DB) {
				lock := &BlockLock{
					LockID:      "active-lock",
					ExecutionID: "exec-4",
					BlockID:     "block-4",
					UserID:      "user-owner",
					LockedBy:    "Owner User",
					ExpiresAt:   time.Now().Add(1 * time.Hour),
				}
				db.Create(lock)
			},
			executionID: "exec-4",
			blockID:     "block-4",
			userID:      "user-other",
			userName:    "Other User",
			duration:    5 * time.Minute,
			wantErr:     ErrLockAlreadyHeld,
			wantLock:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := setupBlockLockTestDB(t)
			tt.setup(db)

			repo := NewBlockLockRepository(db)
			lock, err := repo.AcquireLock(tt.executionID, tt.blockID, tt.userID, tt.userName, tt.duration)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, lock)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, lock)
				assert.Equal(t, tt.executionID, lock.ExecutionID)
				assert.Equal(t, tt.blockID, lock.BlockID)
				assert.Equal(t, tt.userID, lock.UserID)
				assert.Equal(t, tt.userName, lock.LockedBy)
				assert.True(t, lock.ExpiresAt.After(time.Now()))
			}
		})
	}
}

func TestBlockLockRepository_ReleaseLock(t *testing.T) {
	tests := []struct {
		name        string
		setup       func(*gorm.DB)
		executionID string
		blockID     string
		userID      string
		wantDeleted bool
	}{
		{
			name: "release existing lock",
			setup: func(db *gorm.DB) {
				lock := &BlockLock{
					LockID:      "lock-to-release",
					ExecutionID: "exec-1",
					BlockID:     "block-1",
					UserID:      "user-1",
					LockedBy:    "User One",
					ExpiresAt:   time.Now().Add(1 * time.Hour),
				}
				db.Create(lock)
			},
			executionID: "exec-1",
			blockID:     "block-1",
			userID:      "user-1",
			wantDeleted: true,
		},
		{
			name:        "release non-existent lock",
			setup:       func(db *gorm.DB) {},
			executionID: "exec-nonexistent",
			blockID:     "block-nonexistent",
			userID:      "user-nonexistent",
			wantDeleted: false,
		},
		{
			name: "release lock with wrong user",
			setup: func(db *gorm.DB) {
				lock := &BlockLock{
					LockID:      "lock-wrong-user",
					ExecutionID: "exec-2",
					BlockID:     "block-2",
					UserID:      "user-correct",
					LockedBy:    "Correct User",
					ExpiresAt:   time.Now().Add(1 * time.Hour),
				}
				db.Create(lock)
			},
			executionID: "exec-2",
			blockID:     "block-2",
			userID:      "user-wrong",
			wantDeleted: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := setupBlockLockTestDB(t)
			tt.setup(db)

			repo := NewBlockLockRepository(db)
			err := repo.ReleaseLock(tt.executionID, tt.blockID, tt.userID)
			assert.NoError(t, err)

			var count int64
			db.Model(&BlockLock{}).Where("execution_id = ? AND block_id = ? AND user_id = ?", tt.executionID, tt.blockID, tt.userID).Count(&count)
			if tt.wantDeleted {
				assert.Equal(t, int64(0), count)
			}
		})
	}
}

func TestBlockLockRepository_GetLock(t *testing.T) {
	tests := []struct {
		name        string
		setup       func(*gorm.DB) *BlockLock
		executionID string
		blockID     string
		wantErr     bool
		wantNil     bool
	}{
		{
			name: "get existing lock",
			setup: func(db *gorm.DB) *BlockLock {
				lock := &BlockLock{
					LockID:      "lock-get",
					ExecutionID: "exec-1",
					BlockID:     "block-1",
					UserID:      "user-1",
					LockedBy:    "User One",
					ExpiresAt:   time.Now().Add(1 * time.Hour),
				}
				db.Create(lock)
				return lock
			},
			executionID: "exec-1",
			blockID:     "block-1",
			wantErr:     false,
			wantNil:     false,
		},
		{
			name:        "get non-existent lock",
			setup:       func(db *gorm.DB) *BlockLock { return nil },
			executionID: "exec-nonexistent",
			blockID:     "block-nonexistent",
			wantErr:     true,
			wantNil:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := setupBlockLockTestDB(t)
			expectedLock := tt.setup(db)

			repo := NewBlockLockRepository(db)
			lock, err := repo.GetLock(tt.executionID, tt.blockID)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, lock)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, lock)
				assert.Equal(t, expectedLock.ExecutionID, lock.ExecutionID)
				assert.Equal(t, expectedLock.BlockID, lock.BlockID)
				assert.Equal(t, expectedLock.UserID, lock.UserID)
				assert.Equal(t, expectedLock.LockedBy, lock.LockedBy)
			}
		})
	}
}

func TestBlockLockRepository_GetAllLocksForExecution(t *testing.T) {
	tests := []struct {
		name          string
		setup         func(*gorm.DB)
		executionID   string
		expectedCount int
	}{
		{
			name: "get all locks for execution with multiple locks",
			setup: func(db *gorm.DB) {
				locks := []BlockLock{
					{
						LockID:      "lock-1",
						ExecutionID: "exec-1",
						BlockID:     "block-1",
						UserID:      "user-1",
						LockedBy:    "User One",
						ExpiresAt:   time.Now().Add(1 * time.Hour),
					},
					{
						LockID:      "lock-2",
						ExecutionID: "exec-1",
						BlockID:     "block-2",
						UserID:      "user-2",
						LockedBy:    "User Two",
						ExpiresAt:   time.Now().Add(1 * time.Hour),
					},
					{
						LockID:      "lock-3",
						ExecutionID: "exec-2",
						BlockID:     "block-3",
						UserID:      "user-3",
						LockedBy:    "User Three",
						ExpiresAt:   time.Now().Add(1 * time.Hour),
					},
				}
				db.Create(&locks)
			},
			executionID:   "exec-1",
			expectedCount: 2,
		},
		{
			name:          "get locks for execution with no locks",
			setup:         func(db *gorm.DB) {},
			executionID:   "exec-empty",
			expectedCount: 0,
		},
		{
			name: "get locks for execution ignores other executions",
			setup: func(db *gorm.DB) {
				locks := []BlockLock{
					{
						LockID:      "lock-a",
						ExecutionID: "exec-target",
						BlockID:     "block-a",
						UserID:      "user-a",
						LockedBy:    "User A",
						ExpiresAt:   time.Now().Add(1 * time.Hour),
					},
					{
						LockID:      "lock-b",
						ExecutionID: "exec-other",
						BlockID:     "block-b",
						UserID:      "user-b",
						LockedBy:    "User B",
						ExpiresAt:   time.Now().Add(1 * time.Hour),
					},
				}
				db.Create(&locks)
			},
			executionID:   "exec-target",
			expectedCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := setupBlockLockTestDB(t)
			tt.setup(db)

			repo := NewBlockLockRepository(db)
			locks, err := repo.GetAllLocksForExecution(tt.executionID)

			assert.NoError(t, err)
			assert.Len(t, locks, tt.expectedCount)

			for _, lock := range locks {
				assert.Equal(t, tt.executionID, lock.ExecutionID)
			}
		})
	}
}

func TestBlockLockRepository_CleanupExpiredLocks(t *testing.T) {
	tests := []struct {
		name              string
		setup             func(*gorm.DB)
		executionID       string
		expectedRemaining int
		expectedDeleted   int
	}{
		{
			name: "cleanup expired locks only",
			setup: func(db *gorm.DB) {
				locks := []BlockLock{
					{
						LockID:      "expired-1",
						ExecutionID: "exec-1",
						BlockID:     "block-1",
						UserID:      "user-1",
						LockedBy:    "User One",
						ExpiresAt:   time.Now().Add(-1 * time.Hour),
					},
					{
						LockID:      "expired-2",
						ExecutionID: "exec-1",
						BlockID:     "block-2",
						UserID:      "user-2",
						LockedBy:    "User Two",
						ExpiresAt:   time.Now().Add(-30 * time.Minute),
					},
					{
						LockID:      "active-1",
						ExecutionID: "exec-1",
						BlockID:     "block-3",
						UserID:      "user-3",
						LockedBy:    "User Three",
						ExpiresAt:   time.Now().Add(1 * time.Hour),
					},
				}
				db.Create(&locks)
			},
			executionID:       "exec-1",
			expectedRemaining: 1,
			expectedDeleted:   2,
		},
		{
			name: "cleanup with no expired locks",
			setup: func(db *gorm.DB) {
				locks := []BlockLock{
					{
						LockID:      "active-1",
						ExecutionID: "exec-2",
						BlockID:     "block-1",
						UserID:      "user-1",
						LockedBy:    "User One",
						ExpiresAt:   time.Now().Add(1 * time.Hour),
					},
					{
						LockID:      "active-2",
						ExecutionID: "exec-2",
						BlockID:     "block-2",
						UserID:      "user-2",
						LockedBy:    "User Two",
						ExpiresAt:   time.Now().Add(2 * time.Hour),
					},
				}
				db.Create(&locks)
			},
			executionID:       "exec-2",
			expectedRemaining: 2,
			expectedDeleted:   0,
		},
		{
			name: "cleanup all locks expired",
			setup: func(db *gorm.DB) {
				locks := []BlockLock{
					{
						LockID:      "expired-1",
						ExecutionID: "exec-3",
						BlockID:     "block-1",
						UserID:      "user-1",
						LockedBy:    "User One",
						ExpiresAt:   time.Now().Add(-1 * time.Hour),
					},
					{
						LockID:      "expired-2",
						ExecutionID: "exec-3",
						BlockID:     "block-2",
						UserID:      "user-2",
						LockedBy:    "User Two",
						ExpiresAt:   time.Now().Add(-2 * time.Hour),
					},
				}
				db.Create(&locks)
			},
			executionID:       "exec-3",
			expectedRemaining: 0,
			expectedDeleted:   2,
		},
		{
			name: "cleanup only affects specified execution",
			setup: func(db *gorm.DB) {
				locks := []BlockLock{
					{
						LockID:      "expired-target",
						ExecutionID: "exec-target",
						BlockID:     "block-1",
						UserID:      "user-1",
						LockedBy:    "User One",
						ExpiresAt:   time.Now().Add(-1 * time.Hour),
					},
					{
						LockID:      "expired-other",
						ExecutionID: "exec-other",
						BlockID:     "block-2",
						UserID:      "user-2",
						LockedBy:    "User Two",
						ExpiresAt:   time.Now().Add(-1 * time.Hour),
					},
				}
				db.Create(&locks)
			},
			executionID:       "exec-target",
			expectedRemaining: 0,
			expectedDeleted:   1,
		},
		{
			name:              "cleanup with no locks",
			setup:             func(db *gorm.DB) {},
			executionID:       "exec-empty",
			expectedRemaining: 0,
			expectedDeleted:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := setupBlockLockTestDB(t)
			tt.setup(db)

			var beforeCount int64
			db.Model(&BlockLock{}).Where("execution_id = ? AND expires_at < ?", tt.executionID, time.Now()).Count(&beforeCount)
			assert.Equal(t, int64(tt.expectedDeleted), beforeCount)

			repo := NewBlockLockRepository(db)
			err := repo.CleanupExpiredLocks(tt.executionID)
			assert.NoError(t, err)

			var afterCount int64
			db.Model(&BlockLock{}).Where("execution_id = ?", tt.executionID).Count(&afterCount)
			assert.Equal(t, int64(tt.expectedRemaining), afterCount)
		})
	}
}

func TestBlockLockRepository_AcquireLock_OverwritesExpired(t *testing.T) {
	db := setupBlockLockTestDB(t)

	oldLock := &BlockLock{
		LockID:      "old-lock-id",
		ExecutionID: "exec-1",
		BlockID:     "block-1",
		UserID:      "user-old",
		LockedBy:    "Old User",
		ExpiresAt:   time.Now().Add(-1 * time.Hour),
	}
	db.Create(oldLock)

	repo := NewBlockLockRepository(db)
	newLock, err := repo.AcquireLock("exec-1", "block-1", "user-new", "New User", 5*time.Minute)

	assert.NoError(t, err)
	assert.NotNil(t, newLock)
	assert.Equal(t, "user-new", newLock.UserID)
	assert.Equal(t, "New User", newLock.LockedBy)
	assert.True(t, newLock.ExpiresAt.After(time.Now()))

	var count int64
	db.Model(&BlockLock{}).Where("execution_id = ? AND block_id = ?", "exec-1", "block-1").Count(&count)
	assert.Equal(t, int64(1), count)
}

func TestBlockLockRepository_AcquireLock_UpdatesExistingForSameUser(t *testing.T) {
	db := setupBlockLockTestDB(t)

	originalLock := &BlockLock{
		LockID:      "original-lock",
		ExecutionID: "exec-1",
		BlockID:     "block-1",
		UserID:      "user-1",
		LockedBy:    "Original Name",
		ExpiresAt:   time.Now().Add(30 * time.Minute),
	}
	db.Create(originalLock)

	time.Sleep(10 * time.Millisecond)

	repo := NewBlockLockRepository(db)
	updatedLock, err := repo.AcquireLock("exec-1", "block-1", "user-1", "Updated Name", 1*time.Hour)

	assert.NoError(t, err)
	assert.NotNil(t, updatedLock)
	assert.Equal(t, "user-1", updatedLock.UserID)
	assert.Equal(t, "Updated Name", updatedLock.LockedBy)
	assert.True(t, updatedLock.ExpiresAt.After(originalLock.ExpiresAt))

	var count int64
	db.Model(&BlockLock{}).Where("execution_id = ? AND block_id = ?", "exec-1", "block-1").Count(&count)
	assert.Equal(t, int64(1), count)
}

func TestBlockLockRepository_Integration(t *testing.T) {
	db := setupBlockLockTestDB(t)
	repo := NewBlockLockRepository(db)

	lock1, err := repo.AcquireLock("exec-integration", "block-1", "user-1", "User One", 5*time.Minute)
	assert.NoError(t, err)
	assert.NotNil(t, lock1)

	_, err = repo.AcquireLock("exec-integration", "block-1", "user-2", "User Two", 5*time.Minute)
	assert.ErrorIs(t, err, ErrLockAlreadyHeld)

	sameUserLock, err := repo.AcquireLock("exec-integration", "block-1", "user-1", "User One", 10*time.Minute)
	assert.NoError(t, err)
	assert.NotNil(t, sameUserLock)

	err = repo.ReleaseLock("exec-integration", "block-1", "user-1")
	assert.NoError(t, err)

	lock3, err := repo.AcquireLock("exec-integration", "block-1", "user-2", "User Two", 5*time.Minute)
	assert.NoError(t, err)
	assert.NotNil(t, lock3)

	allLocks, err := repo.GetAllLocksForExecution("exec-integration")
	assert.NoError(t, err)
	assert.Len(t, allLocks, 1)

	fetchedLock, err := repo.GetLock("exec-integration", "block-1")
	assert.NoError(t, err)
	assert.Equal(t, "user-2", fetchedLock.UserID)
}
