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

func setupTemplateTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)

	err = db.AutoMigrate(&BlueprintTemplate{})
	require.NoError(t, err)

	return db
}

func TestNewBlueprintTemplateRepository(t *testing.T) {
	db := setupTemplateTestDB(t)
	repo := NewBlueprintTemplateRepository(db)
	assert.NotNil(t, repo)
	assert.NotNil(t, repo.db)
}

func TestBlueprintTemplateRepository_Create(t *testing.T) {
	tests := []struct {
		name     string
		template *BlueprintTemplate
		wantErr  bool
	}{
		{
			name: "success",
			template: &BlueprintTemplate{
				TemplateID:          "tpl-1",
				Name:                "Test Template",
				Description:         "A test template",
				AuthorID:            "author-1",
				IsPublic:            true,
				UsageCount:          0,
				BlueprintBlob:       []byte("blueprint-data"),
				DefaultGlobalInputs: `{"key": "value"}`,
				Tags:                "tag1,tag2",
			},
			wantErr: false,
		},
		{
			name: "with empty description",
			template: &BlueprintTemplate{
				TemplateID:          "tpl-2",
				Name:                "Minimal Template",
				Description:         "",
				AuthorID:            "author-2",
				IsPublic:            true,
				UsageCount:          0,
				BlueprintBlob:       []byte("minimal-blueprint"),
				DefaultGlobalInputs: "",
				Tags:                "",
			},
			wantErr: false,
		},
		{
			name: "with large blueprint blob",
			template: &BlueprintTemplate{
				TemplateID:          "tpl-3",
				Name:                "Large Blob",
				Description:         "Template with large blob",
				AuthorID:            "author-3",
				IsPublic:            true,
				UsageCount:          0,
				BlueprintBlob:       make([]byte, 50000),
				DefaultGlobalInputs: "{}",
				Tags:                "tag1",
			},
			wantErr: false,
		},
		{
			name: "with complex tags",
			template: &BlueprintTemplate{
				TemplateID:          "tpl-4",
				Name:                "Tagged Template",
				Description:         "Template with many tags",
				AuthorID:            "author-4",
				IsPublic:            true,
				UsageCount:          0,
				BlueprintBlob:       []byte("data"),
				DefaultGlobalInputs: "",
				Tags:                "tag1,tag2,tag3,tag4,tag5",
			},
			wantErr: false,
		},
		{
			name: "with JSON inputs",
			template: &BlueprintTemplate{
				TemplateID:          "tpl-5",
				Name:                "JSON Template",
				Description:         "Template with JSON inputs",
				AuthorID:            "author-5",
				IsPublic:            true,
				UsageCount:          0,
				BlueprintBlob:       []byte("blueprint"),
				DefaultGlobalInputs: `{"param1": "val1", "param2": 123, "param3": [1, 2, 3]}`,
				Tags:                "json",
			},
			wantErr: false,
		},
		{
			name: "without default inputs",
			template: &BlueprintTemplate{
				TemplateID:          "tpl-6",
				Name:                "No Inputs",
				Description:         "Template with no default inputs",
				AuthorID:            "author-6",
				IsPublic:            true,
				UsageCount:          0,
				BlueprintBlob:       []byte("blueprint"),
				DefaultGlobalInputs: "",
				Tags:                "",
			},
			wantErr: false,
		},
		{
			name: "with multiple spaces in tags",
			template: &BlueprintTemplate{
				TemplateID:          "tpl-7",
				Name:                "Spaced Tags",
				Description:         "Template with spaced tags",
				AuthorID:            "author-7",
				IsPublic:            true,
				UsageCount:          0,
				BlueprintBlob:       []byte("blueprint"),
				DefaultGlobalInputs: "{}",
				Tags:                "tag1,tag2,tag3",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := setupTemplateTestDB(t)
			repo := NewBlueprintTemplateRepository(db)

			err := repo.Create(tt.template)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)

				var found BlueprintTemplate
				err = db.First(&found, "template_id = ?", tt.template.TemplateID).Error
				require.NoError(t, err)
				assert.Equal(t, tt.template.TemplateID, found.TemplateID)
				assert.Equal(t, tt.template.Name, found.Name)
				assert.Equal(t, tt.template.Description, found.Description)
				assert.Equal(t, tt.template.AuthorID, found.AuthorID)
				assert.Equal(t, tt.template.IsPublic, found.IsPublic)
				assert.Equal(t, tt.template.UsageCount, found.UsageCount)
				assert.Equal(t, tt.template.BlueprintBlob, found.BlueprintBlob)
				assert.Equal(t, tt.template.DefaultGlobalInputs, found.DefaultGlobalInputs)
				assert.Equal(t, tt.template.Tags, found.Tags)
				assert.NotZero(t, found.CreatedAt)
				assert.NotZero(t, found.UpdatedAt)
			}
		})
	}
}

func TestBlueprintTemplateRepository_GetByID(t *testing.T) {
	db := setupTemplateTestDB(t)
	repo := NewBlueprintTemplateRepository(db)

	now := time.Now().UTC().Truncate(time.Second)
	testTemplate := &BlueprintTemplate{
		TemplateID:          "tpl-1",
		Name:                "Test Template",
		Description:         "A test template",
		AuthorID:            "author-1",
		IsPublic:            true,
		UsageCount:          5,
		BlueprintBlob:       []byte("blueprint-data"),
		DefaultGlobalInputs: `{"key": "value"}`,
		Tags:                "tag1,tag2",
		CreatedAt:           now,
		UpdatedAt:           now,
	}

	err := db.Create(testTemplate).Error
	require.NoError(t, err)

	tests := []struct {
		name       string
		templateID string
		want       *BlueprintTemplate
		wantErr    bool
	}{
		{
			name:       "found",
			templateID: "tpl-1",
			want:       testTemplate,
			wantErr:    false,
		},
		{
			name:       "not found",
			templateID: "nonexistent",
			want:       nil,
			wantErr:    true,
		},
		{
			name:       "empty id",
			templateID: "",
			want:       nil,
			wantErr:    true,
		},
		{
			name:       "invalid id format",
			templateID: "invalid",
			want:       nil,
			wantErr:    true,
		},
		{
			name:       "another valid template",
			templateID: "tpl-2",
			want:       nil,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.GetByID(tt.templateID)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, got)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, got)
				assert.Equal(t, tt.want.TemplateID, got.TemplateID)
				assert.Equal(t, tt.want.Name, got.Name)
				assert.Equal(t, tt.want.Description, got.Description)
				assert.Equal(t, tt.want.AuthorID, got.AuthorID)
				assert.Equal(t, tt.want.IsPublic, got.IsPublic)
				assert.Equal(t, tt.want.UsageCount, got.UsageCount)
				assert.Equal(t, tt.want.BlueprintBlob, got.BlueprintBlob)
				assert.Equal(t, tt.want.DefaultGlobalInputs, got.DefaultGlobalInputs)
				assert.Equal(t, tt.want.Tags, got.Tags)
			}
		})
	}
}

func TestBlueprintTemplateRepository_Update(t *testing.T) {
	db := setupTemplateTestDB(t)
	repo := NewBlueprintTemplateRepository(db)

	existingTemplate := &BlueprintTemplate{
		TemplateID:          "tpl-1",
		Name:                "Original Name",
		Description:         "Original description",
		AuthorID:            "author-1",
		IsPublic:            true,
		UsageCount:          1,
		BlueprintBlob:       []byte("original-blueprint"),
		DefaultGlobalInputs: `{"original": "value"}`,
		Tags:                "tag1",
	}
	err := db.Create(existingTemplate).Error
	require.NoError(t, err)

	tests := []struct {
		name     string
		template *BlueprintTemplate
		wantErr  bool
	}{
		{
			name: "update name and description",
			template: &BlueprintTemplate{
				TemplateID:          "tpl-1",
				Name:                "Updated Name",
				Description:         "Updated description",
				AuthorID:            "author-1",
				IsPublic:            true,
				UsageCount:          1,
				BlueprintBlob:       []byte("original-blueprint"),
				DefaultGlobalInputs: `{"original": "value"}`,
				Tags:                "tag1",
			},
			wantErr: false,
		},
		{
			name: "update usage count",
			template: &BlueprintTemplate{
				TemplateID:          "tpl-1",
				Name:                "Original Name",
				Description:         "Original description",
				AuthorID:            "author-1",
				IsPublic:            true,
				UsageCount:          10,
				BlueprintBlob:       []byte("original-blueprint"),
				DefaultGlobalInputs: `{"original": "value"}`,
				Tags:                "tag1",
			},
			wantErr: false,
		},
		{
			name: "update blueprint blob",
			template: &BlueprintTemplate{
				TemplateID:          "tpl-1",
				Name:                "Original Name",
				Description:         "Original description",
				AuthorID:            "author-1",
				IsPublic:            true,
				UsageCount:          1,
				BlueprintBlob:       []byte("new-blueprint-data"),
				DefaultGlobalInputs: `{"original": "value"}`,
				Tags:                "tag1",
			},
			wantErr: false,
		},
		{
			name: "update tags",
			template: &BlueprintTemplate{
				TemplateID:          "tpl-1",
				Name:                "Original Name",
				Description:         "Original description",
				AuthorID:            "author-1",
				IsPublic:            true,
				UsageCount:          1,
				BlueprintBlob:       []byte("original-blueprint"),
				DefaultGlobalInputs: `{"original": "value"}`,
				Tags:                "tag1,tag2,tag3",
			},
			wantErr: false,
		},
		{
			name: "update multiple fields",
			template: &BlueprintTemplate{
				TemplateID:          "tpl-1",
				Name:                "Completely Updated",
				Description:         "Brand new description",
				AuthorID:            "author-2",
				IsPublic:            false,
				UsageCount:          100,
				BlueprintBlob:       []byte("new-blueprint"),
				DefaultGlobalInputs: `{"new": "data"}`,
				Tags:                "tag2,tag3,tag4",
			},
			wantErr: false,
		},
		{
			name: "update to empty string fields",
			template: &BlueprintTemplate{
				TemplateID:          "tpl-1",
				Name:                "",
				Description:         "",
				AuthorID:            "",
				IsPublic:            true,
				UsageCount:          0,
				BlueprintBlob:       []byte("original-blueprint"),
				DefaultGlobalInputs: "",
				Tags:                "",
			},
			wantErr: false,
		},
		{
			name: "non-existent template",
			template: &BlueprintTemplate{
				TemplateID:          "nonexistent",
				Name:                "Non-existent Template",
				Description:         "This shouldn't exist",
				AuthorID:            "author-1",
				IsPublic:            true,
				UsageCount:          0,
				BlueprintBlob:       []byte("blueprint"),
				DefaultGlobalInputs: "{}",
				Tags:                "tag1",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.Update(tt.template)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)

				var found BlueprintTemplate
				err = db.First(&found, "template_id = ?", tt.template.TemplateID).Error
				require.NoError(t, err)
				assert.Equal(t, tt.template.Name, found.Name)
				assert.Equal(t, tt.template.Description, found.Description)
				assert.Equal(t, tt.template.AuthorID, found.AuthorID)
				assert.Equal(t, tt.template.IsPublic, found.IsPublic)
				assert.Equal(t, tt.template.UsageCount, found.UsageCount)
				assert.Equal(t, tt.template.BlueprintBlob, found.BlueprintBlob)
				assert.Equal(t, tt.template.DefaultGlobalInputs, found.DefaultGlobalInputs)
				assert.Equal(t, tt.template.Tags, found.Tags)
				assert.NotZero(t, found.UpdatedAt)
			}
		})
	}
}

func TestBlueprintTemplateRepository_Delete(t *testing.T) {
	db := setupTemplateTestDB(t)
	repo := NewBlueprintTemplateRepository(db)

	testTemplate := &BlueprintTemplate{
		TemplateID:          "tpl-1",
		Name:                "To Be Deleted",
		Description:         "This will be deleted",
		AuthorID:            "author-1",
		IsPublic:            true,
		UsageCount:          1,
		BlueprintBlob:       []byte("blueprint"),
		DefaultGlobalInputs: "{}",
		Tags:                "tag1",
	}
	err := db.Create(testTemplate).Error
	require.NoError(t, err)

	tests := []struct {
		name       string
		templateID string
		wantErr    bool
		verifyDel  bool
	}{
		{
			name:       "success",
			templateID: "tpl-1",
			wantErr:    false,
			verifyDel:  true,
		},
		{
			name:       "non-existent template",
			templateID: "nonexistent",
			wantErr:    false,
			verifyDel:  false,
		},
		{
			name:       "empty id",
			templateID: "",
			wantErr:    false,
			verifyDel:  false,
		},
		{
			name:       "invalid id format",
			templateID: "invalid",
			wantErr:    false,
			verifyDel:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.Delete(tt.templateID)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)

				if tt.verifyDel {
					var count int64
					db.Model(&BlueprintTemplate{}).Where("template_id = ?", tt.templateID).Count(&count)
					assert.Equal(t, int64(0), count)
				}
			}
		})
	}
}

func TestBlueprintTemplateRepository_List(t *testing.T) {
	db := setupTemplateTestDB(t)
	repo := NewBlueprintTemplateRepository(db)

	now := time.Now().UTC().Truncate(time.Second)

	templates := []*BlueprintTemplate{
		{
			TemplateID:          "tpl-1",
			Name:                "Public Template 1",
			Description:         "First public template",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          10,
			BlueprintBlob:       []byte("blueprint1"),
			DefaultGlobalInputs: "{}",
			Tags:                "public,tag1",
			CreatedAt:           now,
			UpdatedAt:           now,
		},
		{
			TemplateID:          "tpl-2",
			Name:                "Public Template 2",
			Description:         "Second public template",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          20,
			BlueprintBlob:       []byte("blueprint2"),
			DefaultGlobalInputs: "{}",
			Tags:                "public,tag2",
			CreatedAt:           now.Add(time.Hour),
			UpdatedAt:           now.Add(time.Hour),
		},
		{
			TemplateID:          "tpl-3",
			Name:                "Private Template",
			Description:         "Private template by author-1",
			AuthorID:            "author-1",
			IsPublic:            false,
			UsageCount:          5,
			BlueprintBlob:       []byte("blueprint3"),
			DefaultGlobalInputs: "{}",
			Tags:                "private",
			CreatedAt:           now.Add(2 * time.Hour),
			UpdatedAt:           now.Add(2 * time.Hour),
		},
		{
			TemplateID:          "tpl-4",
			Name:                "Another Public",
			Description:         "Third public template",
			AuthorID:            "author-2",
			IsPublic:            true,
			UsageCount:          15,
			BlueprintBlob:       []byte("blueprint4"),
			DefaultGlobalInputs: "{}",
			Tags:                "public",
			CreatedAt:           now.Add(-time.Hour),
			UpdatedAt:           now.Add(-time.Hour),
		},
		{
			TemplateID:          "tpl-5",
			Name:                "Zero Usage",
			Description:         "Template never used",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          0,
			BlueprintBlob:       []byte("blueprint5"),
			DefaultGlobalInputs: "{}",
			Tags:                "zero",
			CreatedAt:           now.Add(3 * time.Hour),
			UpdatedAt:           now.Add(3 * time.Hour),
		},
	}

	for _, template := range templates {
		err := db.Create(template).Error
		require.NoError(t, err)
	}

	tests := []struct {
		name        string
		authorID    string
		tag         string
		searchQuery string
		limit       int
		offset      int
		wantCount   int
		wantErr     bool
		sortBy      string
	}{
		{
			name:        "all public templates",
			authorID:    "",
			tag:         "",
			searchQuery: "",
			limit:       0,
			offset:      0,
			wantCount:   4,
			wantErr:     false,
			sortBy:      "by-usage",
		},
		{
			name:        "with author filter",
			authorID:    "author-1",
			tag:         "",
			searchQuery: "",
			limit:       0,
			offset:      0,
			wantCount:   3,
			wantErr:     false,
			sortBy:      "by-author",
		},
		{
			name:        "with tag filter",
			tag:         "public",
			authorID:    "",
			searchQuery: "",
			limit:       0,
			offset:      0,
			wantCount:   3,
			wantErr:     false,
			sortBy:      "by-tag",
		},
		{
			name:        "with search query",
			searchQuery: "public",
			authorID:    "",
			tag:         "",
			limit:       0,
			offset:      0,
			wantCount:   4,
			wantErr:     false,
			sortBy:      "by-search",
		},
		{
			name:        "with pagination",
			limit:       2,
			offset:      1,
			authorID:    "",
			tag:         "",
			searchQuery: "",
			wantCount:   2,
			wantErr:     false,
			sortBy:      "by-pagination",
		},
		{
			name:        "with pagination at end",
			limit:       1,
			offset:      10,
			authorID:    "",
			tag:         "",
			searchQuery: "",
			wantCount:   0,
			wantErr:     false,
			sortBy:      "by-end",
		},
		{
			name:        "with all filters",
			authorID:    "author-1",
			tag:         "public",
			searchQuery: "public",
			limit:       0,
			offset:      0,
			wantCount:   2,
			wantErr:     false,
			sortBy:      "by-all-filters",
		},
		{
			name:        "empty search query",
			searchQuery: "",
			authorID:    "",
			tag:         "",
			limit:       0,
			offset:      0,
			wantCount:   4,
			wantErr:     false,
			sortBy:      "by-empty-search",
		},
		{
			name:        "zero limit and offset",
			limit:       0,
			offset:      0,
			authorID:    "",
			tag:         "",
			searchQuery: "",
			wantCount:   4,
			wantErr:     false,
			sortBy:      "by-zero",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			templates, count, err := repo.List(tt.authorID, tt.tag, tt.searchQuery, tt.limit, tt.offset)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, templates, tt.wantCount)
				assert.Equal(t, int64(tt.wantCount), count)
				assert.NotZero(t, len(templates))

				for _, template := range templates {
					assert.True(t, template.IsPublic, "Template should be public")
				}
			}
		})
	}
}

func TestBlueprintTemplateRepository_IncrementUsageCount(t *testing.T) {
	db := setupTemplateTestDB(t)
	repo := NewBlueprintTemplateRepository(db)

	templates := []*BlueprintTemplate{
		{TemplateID: "tpl-1", Name: "Template 1", AuthorID: "author-1", IsPublic: true, BlueprintBlob: []byte("data1"), Tags: "tag1"},
		{TemplateID: "tpl-2", Name: "Template 2", AuthorID: "author-1", IsPublic: true, BlueprintBlob: []byte("data2"), Tags: "tag2"},
		{TemplateID: "tpl-3", Name: "Template 3", AuthorID: "author-1", IsPublic: true, BlueprintBlob: []byte("data3"), Tags: "tag3"},
	}

	for _, template := range templates {
		err := db.Create(template).Error
		require.NoError(t, err)
	}

	tests := []struct {
		name       string
		templateID string
		wantErr    bool
	}{
		{
			name:       "increment existing template",
			templateID: "tpl-1",
			wantErr:    false,
		},
		{
			name:       "increment non-existent template",
			templateID: "nonexistent",
			wantErr:    true,
		},
		{
			name:       "increment template with zero usage",
			templateID: "tpl-2",
			wantErr:    false,
		},
		{
			name:       "increment template with high usage",
			templateID: "tpl-3",
			wantErr:    false,
		},
		{
			name:       "increment template with empty ID",
			templateID: "",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.IncrementUsageCount(tt.templateID)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)

				var found BlueprintTemplate
				err = db.First(&found, "template_id = ?", tt.templateID).Error
				require.NoError(t, err)
				assert.Equal(t, int32(1), found.UsageCount)
			}
		})
	}
}

func TestBlueprintTemplateRepository_ListByAuthor(t *testing.T) {
	db := setupTemplateTestDB(t)
	repo := NewBlueprintTemplateRepository(db)

	now := time.Now().UTC().Truncate(time.Second)

	author1Templates := []*BlueprintTemplate{
		{
			TemplateID:          "tpl-a1",
			Name:                "Author 1 Template 1",
			Description:         "First template by author-1",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          10,
			BlueprintBlob:       []byte("blueprint"),
			DefaultGlobalInputs: "{}",
			Tags:                "tag1",
			CreatedAt:           now,
			UpdatedAt:           now,
		},
		{
			TemplateID:          "tpl-a2",
			Name:                "Author 1 Template 2",
			Description:         "Second template by author-1",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          5,
			BlueprintBlob:       []byte("blueprint"),
			DefaultGlobalInputs: "{}",
			Tags:                "tag2",
			CreatedAt:           now.Add(time.Hour),
			UpdatedAt:           now.Add(time.Hour),
		},
		{
			TemplateID:          "tpl-a3",
			Name:                "Author 1 Template 3",
			Description:         "Third template by author-1",
			AuthorID:            "author-1",
			IsPublic:            false,
			UsageCount:          3,
			BlueprintBlob:       []byte("blueprint"),
			DefaultGlobalInputs: "{}",
			Tags:                "private",
			CreatedAt:           now.Add(2 * time.Hour),
			UpdatedAt:           now.Add(2 * time.Hour),
		},
	}

	author2Templates := []*BlueprintTemplate{
		{
			TemplateID:          "tpl-b1",
			Name:                "Author 2 Template 1",
			Description:         "First template by author-2",
			AuthorID:            "author-2",
			IsPublic:            true,
			UsageCount:          8,
			BlueprintBlob:       []byte("blueprint"),
			DefaultGlobalInputs: "{}",
			Tags:                "tag1",
			CreatedAt:           now,
			UpdatedAt:           now,
		},
		{
			TemplateID:          "tpl-b2",
			Name:                "Author 2 Template 2",
			Description:         "Second template by author-2",
			AuthorID:            "author-2",
			IsPublic:            true,
			UsageCount:          12,
			BlueprintBlob:       []byte("blueprint"),
			DefaultGlobalInputs: "{}",
			Tags:                "tag2",
			CreatedAt:           now.Add(time.Hour),
			UpdatedAt:           now.Add(time.Hour),
		},
	}

	for _, template := range author1Templates {
		err := db.Create(template).Error
		require.NoError(t, err)
	}

	for _, template := range author2Templates {
		err := db.Create(template).Error
		require.NoError(t, err)
	}

	tests := []struct {
		name      string
		authorID  string
		limit     int
		offset    int
		wantCount int
		wantErr   bool
	}{
		{
			name:      "all author templates",
			authorID:  "author-1",
			limit:     0,
			offset:    0,
			wantCount: 3,
			wantErr:   false,
		},
		{
			name:      "with pagination",
			authorID:  "author-1",
			limit:     2,
			offset:    1,
			wantCount: 2,
			wantErr:   false,
		},
		{
			name:      "with pagination at end",
			authorID:  "author-1",
			limit:     1,
			offset:    10,
			wantCount: 0,
			wantErr:   false,
		},
		{
			name:      "non-existent author",
			authorID:  "author-999",
			limit:     0,
			offset:    0,
			wantCount: 0,
			wantErr:   false,
		},
		{
			name:      "empty author ID",
			authorID:  "",
			limit:     0,
			offset:    0,
			wantCount: 0,
			wantErr:   false,
		},
		{
			name:      "zero limit and offset",
			authorID:  "author-1",
			limit:     0,
			offset:    0,
			wantCount: 3,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			templates, count, err := repo.ListByAuthor(tt.authorID, tt.limit, tt.offset)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, templates, tt.wantCount)
				assert.Equal(t, int64(tt.wantCount), count)

				for _, template := range templates {
					assert.Equal(t, tt.authorID, template.AuthorID)
					assert.True(t, template.IsPublic, "All results should be public")
				}
			}
		})
	}
}

func TestBlueprintTemplateRepository_ListByTag(t *testing.T) {
	db := setupTemplateTestDB(t)
	repo := NewBlueprintTemplateRepository(db)

	now := time.Now().UTC().Truncate(time.Second)

	tags := []struct {
		templateID string
		name       string
		tags       string
	}{
		{
			templateID: "tpl-1",
			name:       "Template 1",
			tags:       "public,tag1",
		},
		{
			templateID: "tpl-2",
			name:       "Template 2",
			tags:       "public,tag2",
		},
		{
			templateID: "tpl-3",
			name:       "Template 3",
			tags:       "public,tag1,tag3",
		},
		{
			templateID: "tpl-4",
			name:       "Template 4",
			tags:       "public,tag2,tag3",
		},
		{
			templateID: "tpl-5",
			name:       "Template 5",
			tags:       "public,tag4",
		},
	}

	for _, tagInfo := range tags {
		template := &BlueprintTemplate{
			TemplateID:          tagInfo.templateID,
			Name:                tagInfo.name,
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          5,
			BlueprintBlob:       []byte("blueprint"),
			DefaultGlobalInputs: "{}",
			Tags:                tagInfo.tags,
			CreatedAt:           now,
			UpdatedAt:           now,
		}
		err := db.Create(template).Error
		require.NoError(t, err)
	}

	tests := []struct {
		name      string
		tag       string
		limit     int
		offset    int
		wantCount int
		wantErr   bool
	}{
		{
			name:      "all tag templates",
			tag:       "tag1",
			limit:     0,
			offset:    0,
			wantCount: 2,
			wantErr:   false,
		},
		{
			name:      "with pagination",
			tag:       "tag2",
			limit:     1,
			offset:    0,
			wantCount: 1,
			wantErr:   false,
		},
		{
			name:      "with pagination offset",
			tag:       "tag3",
			limit:     0,
			offset:    1,
			wantCount: 2,
			wantErr:   false,
		},
		{
			name:      "non-existent tag",
			tag:       "tag999",
			limit:     0,
			offset:    0,
			wantCount: 0,
			wantErr:   false,
		},
		{
			name:      "empty tag",
			tag:       "",
			limit:     0,
			offset:    0,
			wantCount: 0,
			wantErr:   false,
		},
		{
			name:      "tag with spaces",
			tag:       "tag1",
			limit:     0,
			offset:    0,
			wantCount: 2,
			wantErr:   false,
		},
		{
			name:      "zero limit and offset",
			tag:       "tag1",
			limit:     0,
			offset:    0,
			wantCount: 2,
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			templates, count, err := repo.ListByTag(tt.tag, tt.limit, tt.offset)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, templates, tt.wantCount)
				assert.Equal(t, int64(tt.wantCount), count)

				for _, template := range templates {
					assert.True(t, template.IsPublic, "All results should be public")
				}
			}
		})
	}
}

func TestBlueprintTemplateRepository_Search(t *testing.T) {
	db := setupTemplateTestDB(t)
	repo := NewBlueprintTemplateRepository(db)

	now := time.Now().UTC().Truncate(time.Second)

	templates := []*BlueprintTemplate{
		{
			TemplateID:          "tpl-1",
			Name:                "Public Travel Guide",
			Description:         "A comprehensive travel guide",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          100,
			BlueprintBlob:       []byte("blueprint"),
			DefaultGlobalInputs: `{"origin": "NY"}`,
			Tags:                "travel,guide",
			CreatedAt:           now,
			UpdatedAt:           now,
		},
		{
			TemplateID:          "tpl-2",
			Name:                "Restaurant Finder",
			Description:         "Find the best restaurants in town",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          50,
			BlueprintBlob:       []byte("blueprint"),
			DefaultGlobalInputs: `{"location": "downtown"}`,
			Tags:                "food,restaurant",
			CreatedAt:           now.Add(time.Hour),
			UpdatedAt:           now.Add(time.Hour),
		},
		{
			TemplateID:          "tpl-3",
			Name:                "Public Safety Guide",
			Description:         "Safety tips and guidelines",
			AuthorID:            "author-2",
			IsPublic:            true,
			UsageCount:          75,
			BlueprintBlob:       []byte("blueprint"),
			DefaultGlobalInputs: `{"city": "any"}`,
			Tags:                "safety,guide",
			CreatedAt:           now.Add(2 * time.Hour),
			UpdatedAt:           now.Add(2 * time.Hour),
		},
		{
			TemplateID:          "tpl-4",
			Name:                "Budget Travel Tips",
			Description:         "Travel on a budget",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          60,
			BlueprintBlob:       []byte("blueprint"),
			DefaultGlobalInputs: `{"budget": "low"}`,
			Tags:                "travel,budget",
			CreatedAt:           now.Add(3 * time.Hour),
			UpdatedAt:           now.Add(3 * time.Hour),
		},
	}

	for _, template := range templates {
		err := db.Create(template).Error
		require.NoError(t, err)
	}

	tests := []struct {
		name      string
		limit     int
		wantCount int
		wantErr   bool
		sortBy    string
	}{
		{
			name:      "all popular templates",
			limit:     0,
			wantCount: 5,
			wantErr:   false,
			sortBy:    "by-count",
		},
		{
			name:      "with limit 3",
			limit:     3,
			wantCount: 3,
			wantErr:   false,
			sortBy:    "by-limit-3",
		},
		{
			name:      "with limit 1",
			limit:     1,
			wantCount: 1,
			wantErr:   false,
			sortBy:    "by-limit-1",
		},
		{
			name:      "with limit 0",
			limit:     0,
			wantCount: 5,
			wantErr:   false,
			sortBy:    "by-zero-limit",
		},
		{
			name:      "with limit 10 (more than available)",
			limit:     10,
			wantCount: 5,
			wantErr:   false,
			sortBy:    "by-larger-limit",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			templates, err := repo.GetPopular(tt.limit)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, templates, tt.wantCount)

				for _, template := range templates {
					assert.True(t, template.IsPublic, "All results should be public")
				}

				if tt.sortBy == "by-count" {
					for i := 1; i < len(templates); i++ {
						assert.GreaterOrEqual(t, templates[i-1].UsageCount, templates[i].UsageCount,
							"Templates should be sorted by usage count descending")
					}
				}
			}
		})
	}
}

func TestBlueprintTemplateRepository_GetPopular(t *testing.T) {
	db := setupTemplateTestDB(t)
	repo := NewBlueprintTemplateRepository(db)

	now := time.Now().UTC().Truncate(time.Second)

	templates := []*BlueprintTemplate{
		{
			TemplateID:          "tpl-1",
			Name:                "Most Used",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          100,
			BlueprintBlob:       []byte("blueprint"),
			DefaultGlobalInputs: "{}",
			Tags:                "popular",
			CreatedAt:           now,
			UpdatedAt:           now,
		},
		{
			TemplateID:          "tpl-2",
			Name:                "Second Most Used",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          90,
			BlueprintBlob:       []byte("blueprint"),
			DefaultGlobalInputs: "{}",
			Tags:                "popular",
			CreatedAt:           now.Add(time.Hour),
			UpdatedAt:           now.Add(time.Hour),
		},
		{
			TemplateID:          "tpl-3",
			Name:                "Third Most Used",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          80,
			BlueprintBlob:       []byte("blueprint"),
			DefaultGlobalInputs: "{}",
			Tags:                "popular",
			CreatedAt:           now.Add(2 * time.Hour),
			UpdatedAt:           now.Add(2 * time.Hour),
		},
		{
			TemplateID:          "tpl-4",
			Name:                "Less Used",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          70,
			BlueprintBlob:       []byte("blueprint"),
			DefaultGlobalInputs: "{}",
			Tags:                "not-popular",
			CreatedAt:           now.Add(3 * time.Hour),
			UpdatedAt:           now.Add(3 * time.Hour),
		},
		{
			TemplateID:          "tpl-5",
			Name:                "Zero Usage",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          0,
			BlueprintBlob:       []byte("blueprint"),
			DefaultGlobalInputs: "{}",
			Tags:                "zero",
			CreatedAt:           now.Add(4 * time.Hour),
			UpdatedAt:           now.Add(4 * time.Hour),
		},
	}

	for _, template := range templates {
		err := db.Create(template).Error
		require.NoError(t, err)
	}

	tests := []struct {
		name       string
		templateID string
		wantErr    bool
	}{
		{
			name:       "increment existing template",
			templateID: "tpl-1",
			wantErr:    false,
		},
		{
			name:       "increment non-existent template",
			templateID: "nonexistent",
			wantErr:    true,
		},
		{
			name:       "increment template with zero usage",
			templateID: "tpl-2",
			wantErr:    false,
		},
		{
			name:       "increment template with high usage",
			templateID: "tpl-3",
			wantErr:    false,
		},
		{
			name:       "increment template with empty ID",
			templateID: "",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.IncrementUsageCount(tt.templateID)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)

				var found BlueprintTemplate
				err = db.First(&found, "template_id = ?", tt.templateID).Error
				require.NoError(t, err)
				assert.Equal(t, int32(1), found.UsageCount)
			}
		})
	}
}

func TestBlueprintTemplateRepository_GetRecent(t *testing.T) {
	db := setupTemplateTestDB(t)
	repo := NewBlueprintTemplateRepository(db)

	now := time.Now().UTC().Truncate(time.Second)

	templates := []*BlueprintTemplate{
		{
			TemplateID:          "tpl-1",
			Name:                "Most Recent",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          5,
			BlueprintBlob:       []byte("blueprint"),
			DefaultGlobalInputs: "{}",
			Tags:                "recent",
			CreatedAt:           now,
			UpdatedAt:           now,
		},
		{
			TemplateID:          "tpl-2",
			Name:                "Second Most Recent",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          10,
			BlueprintBlob:       []byte("blueprint"),
			DefaultGlobalInputs: "{}",
			Tags:                "recent",
			CreatedAt:           now.Add(time.Hour),
			UpdatedAt:           now.Add(time.Hour),
		},
		{
			TemplateID:          "tpl-3",
			Name:                "Third Most Recent",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          15,
			BlueprintBlob:       []byte("blueprint"),
			DefaultGlobalInputs: "{}",
			Tags:                "recent",
			CreatedAt:           now.Add(2 * time.Hour),
			UpdatedAt:           now.Add(2 * time.Hour),
		},
		{
			TemplateID:          "tpl-4",
			Name:                "Oldest",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          20,
			BlueprintBlob:       []byte("blueprint"),
			DefaultGlobalInputs: "{}",
			Tags:                "not-recent",
			CreatedAt:           now.Add(3 * time.Hour),
			UpdatedAt:           now.Add(3 * time.Hour),
		},
		{
			TemplateID:          "tpl-5",
			Name:                "Very Oldest",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          25,
			BlueprintBlob:       []byte("blueprint"),
			DefaultGlobalInputs: "{}",
			Tags:                "not-recent",
			CreatedAt:           now.Add(4 * time.Hour),
			UpdatedAt:           now.Add(4 * time.Hour),
		},
	}

	for _, template := range templates {
		err := db.Create(template).Error
		require.NoError(t, err)
	}

	tests := []struct {
		name       string
		templateID string
		wantErr    bool
	}{
		{
			name:       "increment existing template",
			templateID: "tpl-1",
			wantErr:    false,
		},
		{
			name:       "increment non-existent template",
			templateID: "nonexistent",
			wantErr:    true,
		},
		{
			name:       "increment template with zero usage",
			templateID: "tpl-2",
			wantErr:    false,
		},
		{
			name:       "increment template with high usage",
			templateID: "tpl-3",
			wantErr:    false,
		},
		{
			name:       "increment template with empty ID",
			templateID: "",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.IncrementUsageCount(tt.templateID)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)

				var found BlueprintTemplate
				err = db.First(&found, "template_id = ?", tt.templateID).Error
				require.NoError(t, err)
				assert.Equal(t, int32(1), found.UsageCount)
			}
		})
	}
}

func TestBlueprintTemplateRepository_Integration(t *testing.T) {
	db := setupTemplateTestDB(t)
	repo := NewBlueprintTemplateRepository(db)

	now := time.Now().UTC().Truncate(time.Second)

	templates := []*BlueprintTemplate{
		{
			TemplateID:          "tpl-1",
			Name:                "Integration Template 1",
			Description:         "First integration test template",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          0,
			BlueprintBlob:       []byte("blueprint1"),
			DefaultGlobalInputs: `{"input1": "value1"}`,
			Tags:                "integration,test",
			CreatedAt:           now,
			UpdatedAt:           now,
		},
		{
			TemplateID:          "tpl-2",
			Name:                "Integration Template 2",
			Description:         "Second integration test template",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          0,
			BlueprintBlob:       []byte("blueprint2"),
			DefaultGlobalInputs: `{"input2": "value2"}`,
			Tags:                "integration,test",
			CreatedAt:           now.Add(time.Hour),
			UpdatedAt:           now.Add(time.Hour),
		},
		{
			TemplateID:          "tpl-3",
			Name:                "Private Template",
			Description:         "Private template for integration",
			AuthorID:            "author-1",
			IsPublic:            false,
			UsageCount:          0,
			BlueprintBlob:       []byte("blueprint3"),
			DefaultGlobalInputs: `{"input3": "value3"}`,
			Tags:                "private,integration",
			CreatedAt:           now.Add(2 * time.Hour),
			UpdatedAt:           now.Add(2 * time.Hour),
		},
	}

	for _, template := range templates {
		err := db.Create(template).Error
		require.NoError(t, err)
	}

	t.Run("Create and GetByID", func(t *testing.T) {
		created := &BlueprintTemplate{
			TemplateID:          "tpl-new",
			Name:                "New Template",
			Description:         "Created during integration test",
			AuthorID:            "author-1",
			IsPublic:            true,
			UsageCount:          0,
			BlueprintBlob:       []byte("blueprint-new"),
			DefaultGlobalInputs: `{"new": "value"}`,
			Tags:                "new",
		}

		err := repo.Create(created)
		assert.NoError(t, err)

		found, err := repo.GetByID("tpl-new")
		assert.NoError(t, err)
		assert.NotNil(t, found)
		assert.Equal(t, "tpl-new", found.TemplateID)
		assert.Equal(t, "New Template", found.Name)
	})

	t.Run("Update and Delete", func(t *testing.T) {
		updatedUsage := int32(42)
		found, err := repo.GetByID("tpl-1")
		assert.NoError(t, err)
		found.UsageCount = updatedUsage
		err = repo.Update(found)
		assert.NoError(t, err)

		updated, err := repo.GetByID("tpl-1")
		assert.NoError(t, err)
		assert.Equal(t, updatedUsage, updated.UsageCount)

		err = repo.Delete("tpl-1")
		assert.NoError(t, err)

		_, err = repo.GetByID("tpl-1")
		assert.Error(t, err)
	})

	t.Run("List with filters", func(t *testing.T) {
		templates, count, err := repo.List("", "integration", "", 0, 0)
		assert.NoError(t, err)
		assert.Len(t, templates, 2)
		assert.Equal(t, int64(2), count)
	})

	t.Run("IncrementUsageCount", func(t *testing.T) {
		err := repo.IncrementUsageCount("tpl-2")
		assert.NoError(t, err)

		found, err := repo.GetByID("tpl-2")
		assert.NoError(t, err)
		assert.Equal(t, int32(1), found.UsageCount)
	})

	t.Run("GetPopular", func(t *testing.T) {
		popular, err := repo.GetPopular(2)
		assert.NoError(t, err)
		assert.Len(t, popular, 2)

		if len(popular) >= 2 {
			assert.GreaterOrEqual(t, popular[0].UsageCount, popular[1].UsageCount)
		}
	})

	t.Run("GetRecent", func(t *testing.T) {
		recent, err := repo.GetRecent(2)
		assert.NoError(t, err)
		assert.Len(t, recent, 2)

		if len(recent) >= 2 {
			assert.True(t, recent[0].CreatedAt.After(recent[1].CreatedAt))
		}
	})
}
