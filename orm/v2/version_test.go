package v2

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupVersionTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	err = db.AutoMigrate(&ItineraryVersion{})
	require.NoError(t, err)

	return db
}

func TestNewItineraryVersionRepository(t *testing.T) {
	db := setupVersionTestDB(t)

	repo := NewItineraryVersionRepository(db)

	assert.NotNil(t, repo)
	assert.Equal(t, db, repo.db)
}

func TestItineraryVersion_TableName(t *testing.T) {
	version := ItineraryVersion{}
	assert.Equal(t, "itinerary_versions", version.TableName())
}

func TestItineraryVersionRepository_Create(t *testing.T) {
	db := setupVersionTestDB(t)
	repo := NewItineraryVersionRepository(db)

	tests := []struct {
		name    string
		version *ItineraryVersion
		wantErr bool
	}{
		{
			name: "create version with all fields",
			version: &ItineraryVersion{
				VersionID:     "v1",
				ExecutionID:   "exec1",
				ContextBlob:   []byte(`{"key": "value"}`),
				BlueprintBlob: []byte(`{"blueprint": "data"}`),
				Metadata:      "initial version",
				CreatedBy:     1,
			},
			wantErr: false,
		},
		{
			name: "create version with parent",
			version: &ItineraryVersion{
				VersionID:       "v2",
				ExecutionID:     "exec1",
				ParentVersionID: strPtr("v1"),
				ContextBlob:     []byte(`{"key": "value2"}`),
				BlueprintBlob:   []byte(`{"blueprint": "data2"}`),
				Metadata:        "second version",
				CreatedBy:       1,
			},
			wantErr: false,
		},
		{
			name: "create version with empty metadata",
			version: &ItineraryVersion{
				VersionID:     "v3",
				ExecutionID:   "exec2",
				ContextBlob:   []byte{},
				BlueprintBlob: []byte{},
				Metadata:      "",
				CreatedBy:     2,
			},
			wantErr: false,
		},
		{
			name: "create version with nil parent",
			version: &ItineraryVersion{
				VersionID:       "v4",
				ExecutionID:     "exec3",
				ParentVersionID: nil,
				ContextBlob:     []byte(`{}`),
				BlueprintBlob:   []byte(`{}`),
				Metadata:        "nil parent version",
				CreatedBy:       1,
			},
			wantErr: false,
		},
		{
			name: "create duplicate version should fail",
			version: &ItineraryVersion{
				VersionID:     "v1",
				ExecutionID:   "exec1",
				ContextBlob:   []byte{},
				BlueprintBlob: []byte{},
				Metadata:      "duplicate",
				CreatedBy:     1,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.Create(tt.version)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				var found ItineraryVersion
				err = db.Where("version_id = ?", tt.version.VersionID).First(&found).Error
				assert.NoError(t, err)
				assert.Equal(t, tt.version.VersionID, found.VersionID)
				assert.Equal(t, tt.version.ExecutionID, found.ExecutionID)
				assert.Equal(t, tt.version.Metadata, found.Metadata)
				assert.Equal(t, tt.version.CreatedBy, found.CreatedBy)
				if tt.version.ParentVersionID != nil {
					assert.Equal(t, *tt.version.ParentVersionID, *found.ParentVersionID)
				}
			}
		})
	}
}

func TestItineraryVersionRepository_GetByVersionID(t *testing.T) {
	db := setupVersionTestDB(t)
	repo := NewItineraryVersionRepository(db)

	now := time.Now()
	versions := []ItineraryVersion{
		{
			VersionID:     "v1",
			ExecutionID:   "exec1",
			ContextBlob:   []byte(`{"data": 1}`),
			BlueprintBlob: []byte(`{"bp": 1}`),
			Metadata:      "first version",
			CreatedBy:     1,
			CreatedAt:     now.Add(-2 * time.Hour),
		},
		{
			VersionID:     "v2",
			ExecutionID:   "exec1",
			ContextBlob:   []byte(`{"data": 2}`),
			BlueprintBlob: []byte(`{"bp": 2}`),
			Metadata:      "second version",
			CreatedBy:     2,
			CreatedAt:     now.Add(-1 * time.Hour),
		},
	}

	for _, v := range versions {
		err := db.Create(&v).Error
		require.NoError(t, err)
	}

	tests := []struct {
		name      string
		versionID string
		want      *ItineraryVersion
		wantErr   bool
	}{
		{
			name:      "find existing version",
			versionID: "v1",
			want:      &versions[0],
			wantErr:   false,
		},
		{
			name:      "find another existing version",
			versionID: "v2",
			want:      &versions[1],
			wantErr:   false,
		},
		{
			name:      "version not found",
			versionID: "nonexistent",
			want:      nil,
			wantErr:   true,
		},
		{
			name:      "empty version id",
			versionID: "",
			want:      nil,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.GetByVersionID(tt.versionID)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, got)
				assert.Equal(t, tt.want.VersionID, got.VersionID)
				assert.Equal(t, tt.want.ExecutionID, got.ExecutionID)
				assert.Equal(t, tt.want.Metadata, got.Metadata)
				assert.Equal(t, tt.want.CreatedBy, got.CreatedBy)
				assert.Equal(t, tt.want.ContextBlob, got.ContextBlob)
				assert.Equal(t, tt.want.BlueprintBlob, got.BlueprintBlob)
			}
		})
	}
}

func TestItineraryVersionRepository_GetHistory(t *testing.T) {
	db := setupVersionTestDB(t)
	repo := NewItineraryVersionRepository(db)

	now := time.Now()

	exec1Versions := []ItineraryVersion{
		{
			VersionID:     "exec1-v1",
			ExecutionID:   "exec1",
			ContextBlob:   []byte(`{}`),
			BlueprintBlob: []byte(`{}`),
			Metadata:      "exec1 first",
			CreatedBy:     1,
			CreatedAt:     now.Add(-3 * time.Hour),
		},
		{
			VersionID:     "exec1-v2",
			ExecutionID:   "exec1",
			ContextBlob:   []byte(`{}`),
			BlueprintBlob: []byte(`{}`),
			Metadata:      "exec1 second",
			CreatedBy:     1,
			CreatedAt:     now.Add(-2 * time.Hour),
		},
		{
			VersionID:     "exec1-v3",
			ExecutionID:   "exec1",
			ContextBlob:   []byte(`{}`),
			BlueprintBlob: []byte(`{}`),
			Metadata:      "exec1 third",
			CreatedBy:     1,
			CreatedAt:     now.Add(-1 * time.Hour),
		},
	}

	exec2Versions := []ItineraryVersion{
		{
			VersionID:     "exec2-v1",
			ExecutionID:   "exec2",
			ContextBlob:   []byte(`{}`),
			BlueprintBlob: []byte(`{}`),
			Metadata:      "exec2 first",
			CreatedBy:     2,
			CreatedAt:     now.Add(-4 * time.Hour),
		},
	}

	for _, v := range append(exec1Versions, exec2Versions...) {
		err := db.Create(&v).Error
		require.NoError(t, err)
	}

	tests := []struct {
		name        string
		executionID string
		wantCount   int
		wantOrder   []string
		wantErr     bool
	}{
		{
			name:        "get history for exec1",
			executionID: "exec1",
			wantCount:   3,
			wantOrder:   []string{"exec1-v1", "exec1-v2", "exec1-v3"},
			wantErr:     false,
		},
		{
			name:        "get history for exec2",
			executionID: "exec2",
			wantCount:   1,
			wantOrder:   []string{"exec2-v1"},
			wantErr:     false,
		},
		{
			name:        "get history for nonexistent execution",
			executionID: "nonexistent",
			wantCount:   0,
			wantOrder:   nil,
			wantErr:     false,
		},
		{
			name:        "get history with empty execution id",
			executionID: "",
			wantCount:   0,
			wantOrder:   nil,
			wantErr:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.GetHistory(tt.executionID)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, got, tt.wantCount)
				if tt.wantOrder != nil {
					for i, versionID := range tt.wantOrder {
						assert.Equal(t, versionID, got[i].VersionID)
					}
				}
			}
		})
	}
}

func TestItineraryVersionRepository_GetLatestVersion(t *testing.T) {
	db := setupVersionTestDB(t)
	repo := NewItineraryVersionRepository(db)

	now := time.Now()

	versions := []ItineraryVersion{
		{
			VersionID:     "v-old",
			ExecutionID:   "exec1",
			ContextBlob:   []byte(`{}`),
			BlueprintBlob: []byte(`{}`),
			Metadata:      "oldest",
			CreatedBy:     1,
			CreatedAt:     now.Add(-3 * time.Hour),
		},
		{
			VersionID:     "v-mid",
			ExecutionID:   "exec1",
			ContextBlob:   []byte(`{}`),
			BlueprintBlob: []byte(`{}`),
			Metadata:      "middle",
			CreatedBy:     1,
			CreatedAt:     now.Add(-2 * time.Hour),
		},
		{
			VersionID:     "v-new",
			ExecutionID:   "exec1",
			ContextBlob:   []byte(`{}`),
			BlueprintBlob: []byte(`{}`),
			Metadata:      "newest",
			CreatedBy:     1,
			CreatedAt:     now.Add(-1 * time.Hour),
		},
		{
			VersionID:     "v-other",
			ExecutionID:   "exec2",
			ContextBlob:   []byte(`{}`),
			BlueprintBlob: []byte(`{}`),
			Metadata:      "other exec",
			CreatedBy:     2,
			CreatedAt:     now,
		},
	}

	for _, v := range versions {
		err := db.Create(&v).Error
		require.NoError(t, err)
	}

	tests := []struct {
		name        string
		executionID string
		wantID      string
		wantErr     bool
	}{
		{
			name:        "get latest for exec1",
			executionID: "exec1",
			wantID:      "v-new",
			wantErr:     false,
		},
		{
			name:        "get latest for exec2",
			executionID: "exec2",
			wantID:      "v-other",
			wantErr:     false,
		},
		{
			name:        "get latest for nonexistent execution",
			executionID: "nonexistent",
			wantID:      "",
			wantErr:     true,
		},
		{
			name:        "get latest with empty execution id",
			executionID: "",
			wantID:      "",
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.GetLatestVersion(tt.executionID)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, got)
				assert.Equal(t, tt.wantID, got.VersionID)
			}
		})
	}
}

func TestItineraryVersionRepository_GetBranch(t *testing.T) {
	db := setupVersionTestDB(t)
	repo := NewItineraryVersionRepository(db)

	now := time.Now()

	parentID := "root"
	child1ID := "child1"
	grandchildID := "grandchild"
	child2ID := "child2"

	versions := []ItineraryVersion{
		{
			VersionID:       parentID,
			ExecutionID:     "exec1",
			ParentVersionID: nil,
			ContextBlob:     []byte(`{}`),
			BlueprintBlob:   []byte(`{}`),
			Metadata:        "root version",
			CreatedBy:       1,
			CreatedAt:       now.Add(-4 * time.Hour),
		},
		{
			VersionID:       child1ID,
			ExecutionID:     "exec1",
			ParentVersionID: &parentID,
			ContextBlob:     []byte(`{}`),
			BlueprintBlob:   []byte(`{}`),
			Metadata:        "first child",
			CreatedBy:       1,
			CreatedAt:       now.Add(-3 * time.Hour),
		},
		{
			VersionID:       grandchildID,
			ExecutionID:     "exec1",
			ParentVersionID: &child1ID,
			ContextBlob:     []byte(`{}`),
			BlueprintBlob:   []byte(`{}`),
			Metadata:        "grandchild",
			CreatedBy:       1,
			CreatedAt:       now.Add(-2 * time.Hour),
		},
		{
			VersionID:       child2ID,
			ExecutionID:     "exec1",
			ParentVersionID: &parentID,
			ContextBlob:     []byte(`{}`),
			BlueprintBlob:   []byte(`{}`),
			Metadata:        "second child (sibling branch)",
			CreatedBy:       1,
			CreatedAt:       now.Add(-1 * time.Hour),
		},
	}

	for _, v := range versions {
		err := db.Create(&v).Error
		require.NoError(t, err)
	}

	tests := []struct {
		name             string
		versionID        string
		wantCount        int
		wantOrder        []string
		wantErr          bool
		wantErrSubstring string
	}{
		{
			name:      "get branch from root (follows first child chain)",
			versionID: parentID,
			wantCount: 3,
			wantOrder: []string{parentID, child1ID, grandchildID},
			wantErr:   false,
		},
		{
			name:      "get branch from child1",
			versionID: child1ID,
			wantCount: 2,
			wantOrder: []string{child1ID, grandchildID},
			wantErr:   false,
		},
		{
			name:      "get branch from grandchild (leaf)",
			versionID: grandchildID,
			wantCount: 1,
			wantOrder: []string{grandchildID},
			wantErr:   false,
		},
		{
			name:      "get branch from child2 (leaf sibling)",
			versionID: child2ID,
			wantCount: 1,
			wantOrder: []string{child2ID},
			wantErr:   false,
		},
		{
			name:             "get branch from nonexistent version",
			versionID:        "nonexistent",
			wantCount:        0,
			wantErr:          true,
			wantErrSubstring: "record not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.GetBranch(tt.versionID)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.wantErrSubstring != "" {
					assert.Contains(t, err.Error(), tt.wantErrSubstring)
				}
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				assert.Len(t, got, tt.wantCount)
				if tt.wantOrder != nil {
					for i, versionID := range tt.wantOrder {
						assert.Equal(t, versionID, got[i].VersionID)
					}
				}
			}
		})
	}
}

func TestItineraryVersionRepository_DeleteVersion(t *testing.T) {
	db := setupVersionTestDB(t)
	repo := NewItineraryVersionRepository(db)

	versions := []ItineraryVersion{
		{
			VersionID:     "v1",
			ExecutionID:   "exec1",
			ContextBlob:   []byte(`{}`),
			BlueprintBlob: []byte(`{}`),
			Metadata:      "version 1",
			CreatedBy:     1,
		},
		{
			VersionID:     "v2",
			ExecutionID:   "exec1",
			ContextBlob:   []byte(`{}`),
			BlueprintBlob: []byte(`{}`),
			Metadata:      "version 2",
			CreatedBy:     1,
		},
	}

	for _, v := range versions {
		err := db.Create(&v).Error
		require.NoError(t, err)
	}

	tests := []struct {
		name      string
		versionID string
		wantErr   bool
	}{
		{
			name:      "delete existing version",
			versionID: "v1",
			wantErr:   false,
		},
		{
			name:      "delete another existing version",
			versionID: "v2",
			wantErr:   false,
		},
		{
			name:      "delete nonexistent version (no error)",
			versionID: "nonexistent",
			wantErr:   false,
		},
		{
			name:      "delete with empty id (no error)",
			versionID: "",
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.DeleteVersion(tt.versionID)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if tt.versionID != "" && tt.versionID != "nonexistent" {
					var count int64
					db.Model(&ItineraryVersion{}).Where("version_id = ?", tt.versionID).Count(&count)
					assert.Equal(t, int64(0), count)
				}
			}
		})
	}
}

func TestItineraryVersionRepository_GetChildren(t *testing.T) {
	db := setupVersionTestDB(t)
	repo := NewItineraryVersionRepository(db)

	parentID := "parent"
	child1ID := "child1"
	child2ID := "child2"
	otherParentID := "other-parent"

	versions := []ItineraryVersion{
		{
			VersionID:       parentID,
			ExecutionID:     "exec1",
			ParentVersionID: nil,
			ContextBlob:     []byte(`{}`),
			BlueprintBlob:   []byte(`{}`),
			Metadata:        "parent",
			CreatedBy:       1,
		},
		{
			VersionID:       child1ID,
			ExecutionID:     "exec1",
			ParentVersionID: &parentID,
			ContextBlob:     []byte(`{}`),
			BlueprintBlob:   []byte(`{}`),
			Metadata:        "child 1",
			CreatedBy:       1,
		},
		{
			VersionID:       child2ID,
			ExecutionID:     "exec1",
			ParentVersionID: &parentID,
			ContextBlob:     []byte(`{}`),
			BlueprintBlob:   []byte(`{}`),
			Metadata:        "child 2",
			CreatedBy:       1,
		},
		{
			VersionID:       otherParentID,
			ExecutionID:     "exec2",
			ParentVersionID: nil,
			ContextBlob:     []byte(`{}`),
			BlueprintBlob:   []byte(`{}`),
			Metadata:        "other parent",
			CreatedBy:       2,
		},
	}

	for _, v := range versions {
		err := db.Create(&v).Error
		require.NoError(t, err)
	}

	tests := []struct {
		name            string
		parentVersionID string
		wantCount       int
		wantIDs         []string
		wantErr         bool
	}{
		{
			name:            "get children of parent with multiple children",
			parentVersionID: parentID,
			wantCount:       2,
			wantIDs:         []string{child1ID, child2ID},
			wantErr:         false,
		},
		{
			name:            "get children of parent with no children",
			parentVersionID: otherParentID,
			wantCount:       0,
			wantIDs:         nil,
			wantErr:         false,
		},
		{
			name:            "get children of nonexistent parent",
			parentVersionID: "nonexistent",
			wantCount:       0,
			wantIDs:         nil,
			wantErr:         false,
		},
		{
			name:            "get children with empty parent id",
			parentVersionID: "",
			wantCount:       0,
			wantIDs:         nil,
			wantErr:         false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.GetChildren(tt.parentVersionID)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, got, tt.wantCount)
				if tt.wantIDs != nil {
					gotIDs := make([]string, len(got))
					for i, v := range got {
						gotIDs[i] = v.VersionID
					}
					assert.ElementsMatch(t, tt.wantIDs, gotIDs)
				}
			}
		})
	}
}

func TestItineraryVersionRepository_Integration(t *testing.T) {
	db := setupVersionTestDB(t)
	repo := NewItineraryVersionRepository(db)

	t.Run("create and retrieve workflow", func(t *testing.T) {
		v1 := &ItineraryVersion{
			VersionID:     "workflow-v1",
			ExecutionID:   "workflow-exec",
			ContextBlob:   []byte(`{"step": 1}`),
			BlueprintBlob: []byte(`{"plan": "initial"}`),
			Metadata:      "initial state",
			CreatedBy:     1,
		}
		err := repo.Create(v1)
		assert.NoError(t, err)

		got, err := repo.GetByVersionID("workflow-v1")
		assert.NoError(t, err)
		assert.Equal(t, "workflow-v1", got.VersionID)
		assert.Equal(t, "workflow-exec", got.ExecutionID)

		v2 := &ItineraryVersion{
			VersionID:       "workflow-v2",
			ExecutionID:     "workflow-exec",
			ParentVersionID: &got.VersionID,
			ContextBlob:     []byte(`{"step": 2}`),
			BlueprintBlob:   []byte(`{"plan": "updated"}`),
			Metadata:        "second state",
			CreatedBy:       1,
		}
		err = repo.Create(v2)
		assert.NoError(t, err)

		history, err := repo.GetHistory("workflow-exec")
		assert.NoError(t, err)
		assert.Len(t, history, 2)

		latest, err := repo.GetLatestVersion("workflow-exec")
		assert.NoError(t, err)
		assert.Equal(t, "workflow-v2", latest.VersionID)

		children, err := repo.GetChildren("workflow-v1")
		assert.NoError(t, err)
		assert.Len(t, children, 1)
		assert.Equal(t, "workflow-v2", children[0].VersionID)

		branch, err := repo.GetBranch("workflow-v1")
		assert.NoError(t, err)
		assert.Len(t, branch, 2)

		err = repo.DeleteVersion("workflow-v2")
		assert.NoError(t, err)

		_, err = repo.GetByVersionID("workflow-v2")
		assert.Error(t, err)
	})
}

func strPtr(s string) *string {
	return &s
}
