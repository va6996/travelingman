package v2

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupSessionTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	err = db.AutoMigrate(&Session{})
	require.NoError(t, err)

	return db
}

func TestNewSessionRepository(t *testing.T) {
	db := setupSessionTestDB(t)

	repo := NewSessionRepository(db)
	assert.NotNil(t, repo)
}

func TestSessionRepository_GetByExecutionID(t *testing.T) {
	db := setupSessionTestDB(t)
	repo := NewSessionRepository(db)

	now := time.Now().UTC().Truncate(time.Second)
	testSession := &Session{
		ExecutionID:   "exec-123",
		BlueprintID:   "bp-456",
		BlueprintBlob: []byte("blueprint-data"),
		ContextBlob:   []byte("context-data"),
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	err := db.Create(testSession).Error
	require.NoError(t, err)

	tests := []struct {
		name        string
		executionID string
		want        *Session
		wantErr     bool
	}{
		{
			name:        "found",
			executionID: "exec-123",
			want:        testSession,
			wantErr:     false,
		},
		{
			name:        "not found",
			executionID: "nonexistent",
			want:        nil,
			wantErr:     true,
		},
		{
			name:        "empty execution id",
			executionID: "",
			want:        nil,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.GetByExecutionID(tt.executionID)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, got)
				assert.Equal(t, tt.want.ExecutionID, got.ExecutionID)
				assert.Equal(t, tt.want.BlueprintID, got.BlueprintID)
				assert.Equal(t, tt.want.BlueprintBlob, got.BlueprintBlob)
				assert.Equal(t, tt.want.ContextBlob, got.ContextBlob)
			}
		})
	}
}

func TestSessionRepository_Create(t *testing.T) {
	db := setupSessionTestDB(t)
	repo := NewSessionRepository(db)

	tests := []struct {
		name    string
		session *Session
		wantErr bool
	}{
		{
			name: "success",
			session: &Session{
				ExecutionID:   "exec-new",
				BlueprintID:   "bp-new",
				BlueprintBlob: []byte("blueprint"),
				ContextBlob:   []byte("context"),
			},
			wantErr: false,
		},
		{
			name: "with empty blobs",
			session: &Session{
				ExecutionID:   "exec-empty-blobs",
				BlueprintID:   "bp-empty",
				BlueprintBlob: nil,
				ContextBlob:   nil,
			},
			wantErr: false,
		},
		{
			name: "with large blobs",
			session: &Session{
				ExecutionID:   "exec-large",
				BlueprintID:   "bp-large",
				BlueprintBlob: make([]byte, 10000),
				ContextBlob:   make([]byte, 10000),
			},
			wantErr: false,
		},
		{
			name: "duplicate execution id",
			session: &Session{
				ExecutionID:   "exec-new",
				BlueprintID:   "bp-dup",
				BlueprintBlob: []byte("dup"),
				ContextBlob:   []byte("dup"),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.Create(tt.session)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)

				var found Session
				err = db.First(&found, "execution_id = ?", tt.session.ExecutionID).Error
				require.NoError(t, err)
				assert.Equal(t, tt.session.ExecutionID, found.ExecutionID)
				assert.Equal(t, tt.session.BlueprintID, found.BlueprintID)
				assert.Equal(t, tt.session.BlueprintBlob, found.BlueprintBlob)
				assert.Equal(t, tt.session.ContextBlob, found.ContextBlob)
				assert.NotZero(t, found.CreatedAt)
				assert.NotZero(t, found.UpdatedAt)
			}
		})
	}
}

func TestSessionRepository_Update(t *testing.T) {
	db := setupSessionTestDB(t)
	repo := NewSessionRepository(db)

	existingSession := &Session{
		ExecutionID:   "exec-update",
		BlueprintID:   "bp-original",
		BlueprintBlob: []byte("original-blueprint"),
		ContextBlob:   []byte("original-context"),
	}
	err := db.Create(existingSession).Error
	require.NoError(t, err)

	tests := []struct {
		name    string
		setup   func()
		session *Session
		wantErr bool
	}{
		{
			name: "update blueprint id",
			session: &Session{
				ExecutionID:   "exec-update",
				BlueprintID:   "bp-updated",
				BlueprintBlob: []byte("original-blueprint"),
				ContextBlob:   []byte("original-context"),
			},
			wantErr: false,
		},
		{
			name: "update blobs",
			session: &Session{
				ExecutionID:   "exec-update",
				BlueprintID:   "bp-updated",
				BlueprintBlob: []byte("new-blueprint"),
				ContextBlob:   []byte("new-context"),
			},
			wantErr: false,
		},
		{
			name: "non-existent session",
			session: &Session{
				ExecutionID:   "exec-nonexistent",
				BlueprintID:   "bp-new",
				BlueprintBlob: []byte("blueprint"),
				ContextBlob:   []byte("context"),
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setup != nil {
				tt.setup()
			}

			err := repo.Update(tt.session)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)

				var found Session
				err = db.First(&found, "execution_id = ?", tt.session.ExecutionID).Error
				require.NoError(t, err)
				assert.Equal(t, tt.session.BlueprintID, found.BlueprintID)
				assert.Equal(t, tt.session.BlueprintBlob, found.BlueprintBlob)
				assert.Equal(t, tt.session.ContextBlob, found.ContextBlob)
			}
		})
	}
}

func TestSessionRepository_Delete(t *testing.T) {
	db := setupSessionTestDB(t)
	repo := NewSessionRepository(db)

	testSession := &Session{
		ExecutionID:   "exec-delete",
		BlueprintID:   "bp-delete",
		BlueprintBlob: []byte("blueprint"),
		ContextBlob:   []byte("context"),
	}
	err := db.Create(testSession).Error
	require.NoError(t, err)

	tests := []struct {
		name        string
		executionID string
		setup       func()
		wantErr     bool
		verifyDel   bool
	}{
		{
			name:        "success",
			executionID: "exec-delete",
			wantErr:     false,
			verifyDel:   true,
		},
		{
			name:        "non-existent session",
			executionID: "exec-nonexistent",
			wantErr:     false,
			verifyDel:   false,
		},
		{
			name:        "empty execution id",
			executionID: "",
			wantErr:     false,
			verifyDel:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setup != nil {
				tt.setup()
			}

			err := repo.Delete(tt.executionID)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)

				if tt.verifyDel {
					var count int64
					db.Model(&Session{}).Where("execution_id = ?", tt.executionID).Count(&count)
					assert.Equal(t, int64(0), count)
				}
			}
		})
	}
}

func TestSessionRepository_CRUDFlow(t *testing.T) {
	db := setupSessionTestDB(t)
	repo := NewSessionRepository(db)

	session := &Session{
		ExecutionID:   "exec-flow",
		BlueprintID:   "bp-flow",
		BlueprintBlob: []byte("initial-blueprint"),
		ContextBlob:   []byte("initial-context"),
	}

	err := repo.Create(session)
	assert.NoError(t, err)

	got, err := repo.GetByExecutionID("exec-flow")
	assert.NoError(t, err)
	assert.Equal(t, "bp-flow", got.BlueprintID)

	got.BlueprintID = "bp-flow-updated"
	got.BlueprintBlob = []byte("updated-blueprint")
	err = repo.Update(got)
	assert.NoError(t, err)

	got, err = repo.GetByExecutionID("exec-flow")
	assert.NoError(t, err)
	assert.Equal(t, "bp-flow-updated", got.BlueprintID)
	assert.Equal(t, []byte("updated-blueprint"), got.BlueprintBlob)

	err = repo.Delete("exec-flow")
	assert.NoError(t, err)

	_, err = repo.GetByExecutionID("exec-flow")
	assert.Error(t, err)
}

func TestSessionRepository_MultipleSessions(t *testing.T) {
	db := setupSessionTestDB(t)
	repo := NewSessionRepository(db)

	sessions := []*Session{
		{ExecutionID: "exec-1", BlueprintID: "bp-1", BlueprintBlob: []byte("b1"), ContextBlob: []byte("c1")},
		{ExecutionID: "exec-2", BlueprintID: "bp-2", BlueprintBlob: []byte("b2"), ContextBlob: []byte("c2")},
		{ExecutionID: "exec-3", BlueprintID: "bp-3", BlueprintBlob: []byte("b3"), ContextBlob: []byte("c3")},
	}

	for _, s := range sessions {
		err := repo.Create(s)
		assert.NoError(t, err)
	}

	for _, expected := range sessions {
		got, err := repo.GetByExecutionID(expected.ExecutionID)
		assert.NoError(t, err)
		assert.Equal(t, expected.BlueprintID, got.BlueprintID)
		assert.Equal(t, expected.BlueprintBlob, got.BlueprintBlob)
	}

	err := repo.Delete("exec-2")
	assert.NoError(t, err)

	_, err = repo.GetByExecutionID("exec-2")
	assert.Error(t, err)

	got, err := repo.GetByExecutionID("exec-1")
	assert.NoError(t, err)
	assert.Equal(t, "bp-1", got.BlueprintID)

	got, err = repo.GetByExecutionID("exec-3")
	assert.NoError(t, err)
	assert.Equal(t, "bp-3", got.BlueprintID)
}
