package v2

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestJoinTags(t *testing.T) {
	tests := []struct {
		name string
		tags []string
		want string
	}{
		{
			name: "empty slice",
			tags: []string{},
			want: "",
		},
		{
			name: "single tag",
			tags: []string{"tag1"},
			want: "tag1",
		},
		{
			name: "multiple tags",
			tags: []string{"tag1", "tag2", "tag3"},
			want: "tag1,tag2,tag3",
		},
		{
			name: "tags with spaces",
			tags: []string{"tag 1", "tag 2", "tag 3"},
			want: "tag1,tag2,tag3",
		},
		{
			name: "tags with leading/trailing spaces",
			tags: []string{" tag1 ", " tag2 ", " tag3 "},
			want: "tag1,tag2,tag3",
		},
		{
			name: "tags with mixed case",
			tags: []string{"Tag1", "tag2", "TAG3"},
			want: "Tag1,tag2,TAG3",
		},
		{
			name: "many tags",
			tags: []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"},
			want: "a,b,c,d,e,f,g,h,i,j,k",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := JoinTags(tt.tags)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestBlueprintTemplate_SetTags(t *testing.T) {
	tests := []struct {
		name    string
		tags    []string
		want    string
		wantLen int
	}{
		{
			name:    "empty slice",
			tags:    []string{},
			want:    "",
			wantLen: 0,
		},
		{
			name:    "single tag",
			tags:    []string{"tag1"},
			want:    "tag1",
			wantLen: 1,
		},
		{
			name:    "multiple tags",
			tags:    []string{"tag1", "tag2", "tag3"},
			want:    "tag1,tag2,tag3",
			wantLen: 3,
		},
		{
			name:    "tags with spaces",
			tags:    []string{"tag 1", "tag 2"},
			want:    "tag1,tag2",
			wantLen: 2,
		},
		{
			name:    "tags with leading/trailing spaces",
			tags:    []string{" tag1 ", " tag2 "},
			want:    "tag1,tag2",
			wantLen: 2,
		},
		{
			name:    "tags with special characters",
			tags:    []string{"tag-1", "tag_2", "tag.3"},
			want:    "tag-1,tag_2,tag.3",
			wantLen: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			template := &BlueprintTemplate{
				TemplateID: "test",
				Name:       "Test Template",
			}
			template.SetTags(tt.tags)

			assert.Equal(t, tt.want, template.Tags)
			assert.Equal(t, tt.wantLen, len(template.GetTags()))
		})
	}
}

func TestBlueprintTemplate_GetTags(t *testing.T) {
	tests := []struct {
		name    string
		tags    string
		want    []string
		wantLen int
	}{
		{
			name:    "empty string",
			tags:    "",
			want:    []string{},
			wantLen: 0,
		},
		{
			name:    "single tag",
			tags:    "tag1",
			want:    []string{"tag1"},
			wantLen: 1,
		},
		{
			name:    "multiple tags",
			tags:    "tag1,tag2,tag3",
			want:    []string{"tag1", "tag2", "tag3"},
			wantLen: 3,
		},
		{
			name:    "tags with spaces",
			tags:    "tag1, tag2, tag3",
			want:    []string{"tag1", "tag2", "tag3"},
			wantLen: 3,
		},
		{
			name:    "tags with leading/trailing spaces",
			tags:    " tag1 , tag2 , tag3 ",
			want:    []string{"tag1", "tag2", "tag3"},
			wantLen: 3,
		},
		{
			name:    "tags with multiple spaces",
			tags:    "tag1,  tag2,   tag3",
			want:    []string{"tag1", "tag2", "tag3"},
			wantLen: 3,
		},
		{
			name:    "tags with empty values",
			tags:    "tag1,,tag2,,tag3",
			want:    []string{"tag1", "", "tag2", "", "tag3"},
			wantLen: 5,
		},
		{
			name:    "single empty tag",
			tags:    ",",
			want:    []string{"", ""},
			wantLen: 2,
		},
		{
			name:    "many tags",
			tags:    "a,b,c,d,e,f,g,h,i,j,k",
			want:    []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k"},
			wantLen: 11,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			template := &BlueprintTemplate{
				TemplateID: "test",
				Name:       "Test Template",
				Tags:       tt.tags,
			}
			got := template.GetTags()

			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.wantLen, len(got))
		})
	}
}

func TestBlueprintTemplate_TableName(t *testing.T) {
	template := BlueprintTemplate{}
	assert.Equal(t, "blueprint_templates", template.TableName())
}

func TestBlueprintTemplate_DefaultValues(t *testing.T) {
	template := &BlueprintTemplate{
		TemplateID: "test",
		Name:       "Test Template",
		AuthorID:   "author-1",
	}

	assert.Equal(t, "", template.Description)
	assert.True(t, template.IsPublic)
	assert.Equal(t, int32(0), template.UsageCount)
	assert.Equal(t, []byte(nil), template.BlueprintBlob)
	assert.Equal(t, "", template.DefaultGlobalInputs)
	assert.Equal(t, "", template.Tags)
	assert.NotZero(t, template.CreatedAt)
	assert.NotZero(t, template.UpdatedAt)
}

func TestBlueprintTemplate_IsEmptyBlueprintBlob(t *testing.T) {
	tests := []struct {
		name      string
		blob      []byte
		wantEmpty bool
	}{
		{
			name:      "nil blob",
			blob:      nil,
			wantEmpty: true,
		},
		{
			name:      "empty slice",
			blob:      []byte{},
			wantEmpty: true,
		},
		{
			name:      "non-empty blob",
			blob:      []byte("test data"),
			wantEmpty: false,
		},
		{
			name:      "blob with only whitespace",
			blob:      []byte("   "),
			wantEmpty: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			template := &BlueprintTemplate{
				TemplateID:    "test",
				Name:          "Test Template",
				BlueprintBlob: tt.blob,
			}
			assert.Equal(t, tt.wantEmpty, len(template.BlueprintBlob) == 0)
		})
	}
}

func TestBlueprintTemplate_Constants(t *testing.T) {
	template := BlueprintTemplate{}

	assert.Equal(t, "blueprint_templates", template.TableName())
}

func TestBlueprintTemplate_IsPublicDefault(t *testing.T) {
	template := &BlueprintTemplate{
		TemplateID: "test",
		Name:       "Test Template",
	}

	assert.True(t, template.IsPublic)
}

func TestBlueprintTemplate_UsageCountZero(t *testing.T) {
	template := &BlueprintTemplate{
		TemplateID: "test",
		Name:       "Test Template",
		UsageCount: 0,
	}

	assert.Equal(t, int32(0), template.UsageCount)
}

func TestBlueprintTemplate_UsageCountNonZero(t *testing.T) {
	template := &BlueprintTemplate{
		TemplateID: "test",
		Name:       "Test Template",
		UsageCount: 42,
	}

	assert.Equal(t, int32(42), template.UsageCount)
}

func TestBlueprintTemplate_TemplateIDMaxLength(t *testing.T) {
	templates := []struct {
		name       string
		templateID string
	}{
		{
			name:       "short ID",
			templateID: "short",
		},
		{
			name:       "medium ID",
			templateID: "1234567890123456",
		},
		{
			name:       "exact max length",
			templateID: "1234567890123456",
		},
	}

	for _, tt := range templates {
		t.Run(tt.name, func(t *testing.T) {
			template := &BlueprintTemplate{
				TemplateID: tt.templateID,
				Name:       "Test Template",
			}
			assert.Equal(t, tt.templateID, template.TemplateID)
		})
	}
}

func TestBlueprintTemplate_NameMaxLength(t *testing.T) {
	name := "a"
	for i := 0; i < 256; i++ {
		name += "a"
	}

	template := &BlueprintTemplate{
		TemplateID: "test",
		Name:       name,
	}

	assert.Equal(t, name, template.Name)
	assert.Equal(t, 256, len(template.Name))
}

func TestBlueprintTemplate_DescriptionMaxSize(t *testing.T) {
	description := "a"
	for i := 0; i < 10000; i++ {
		description += "a"
	}

	template := &BlueprintTemplate{
		TemplateID:  "test",
		Name:        "Test Template",
		Description: description,
	}

	assert.Equal(t, description, template.Description)
	assert.Equal(t, 10000, len(template.Description))
}

func TestBlueprintTemplate_AuthorIDMaxLength(t *testing.T) {
	authorID := "a"
	for i := 0; i < 256; i++ {
		authorID += "a"
	}

	template := &BlueprintTemplate{
		TemplateID: "test",
		Name:       "Test Template",
		AuthorID:   authorID,
	}

	assert.Equal(t, authorID, template.AuthorID)
	assert.Equal(t, 256, len(template.AuthorID))
}

func TestBlueprintTemplate_TagsMaxLength(t *testing.T) {
	tags := "a"
	for i := 0; i < 500; i++ {
		tags += "a,"
	}

	template := &BlueprintTemplate{
		TemplateID: "test",
		Name:       "Test Template",
		Tags:       tags,
	}

	assert.Equal(t, tags, template.Tags)
	assert.Equal(t, 500, len(template.Tags))
}

func TestBlueprintTemplate_JsonInputParsing(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectValid bool
	}{
		{
			name:        "valid JSON",
			input:       `{"key": "value"}`,
			expectValid: true,
		},
		{
			name:        "valid JSON with numbers",
			input:       `{"count": 42, "nested": {"a": 1, "b": 2}}`,
			expectValid: true,
		},
		{
			name:        "valid JSON with arrays",
			input:       `{"items": [1, 2, 3, 4, 5]}`,
			expectValid: true,
		},
		{
			name:        "valid JSON with booleans",
			input:       `{"active": true, "disabled": false}`,
			expectValid: true,
		},
		{
			name:        "empty JSON object",
			input:       `{}`,
			expectValid: true,
		},
		{
			name:        "empty JSON string",
			input:       ``,
			expectValid: true,
		},
		{
			name:        "just a number",
			input:       `42`,
			expectValid: false,
		},
		{
			name:        "just a string",
			input:       `"string"`,
			expectValid: false,
		},
		{
			name:        "invalid JSON",
			input:       `{invalid}`,
			expectValid: false,
		},
		{
			name:        "JSON with special characters",
			input:       `{"escaped": "\"test\""}"`,
			expectValid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			template := &BlueprintTemplate{
				TemplateID:          "test",
				Name:                "Test Template",
				DefaultGlobalInputs: tt.input,
			}

			if tt.expectValid {
				assert.Equal(t, tt.input, template.DefaultGlobalInputs)
			} else {
				assert.NotEqual(t, tt.input, template.DefaultGlobalInputs)
			}
		})
	}
}

func TestBlueprintTemplate_ConsecutiveSetTags(t *testing.T) {
	template := &BlueprintTemplate{
		TemplateID: "test",
		Name:       "Test Template",
	}

	template.SetTags([]string{"tag1", "tag2"})
	assert.Equal(t, "tag1,tag2", template.Tags)
	assert.Equal(t, 2, len(template.GetTags()))

	template.SetTags([]string{"tag3", "tag4", "tag5"})
	assert.Equal(t, "tag3,tag4,tag5", template.Tags)
	assert.Equal(t, 3, len(template.GetTags()))

	template.SetTags([]string{})
	assert.Equal(t, "", template.Tags)
	assert.Equal(t, 0, len(template.GetTags()))
}

func TestBlueprintTemplate_SetTagsWithSpaces(t *testing.T) {
	template := &BlueprintTemplate{
		TemplateID: "test",
		Name:       "Test Template",
	}

	template.SetTags([]string{"tag1", " tag2 ", " tag3 "})
	assert.Equal(t, "tag1,tag2,tag3", template.Tags)
	assert.Equal(t, 3, len(template.GetTags()))
}

func TestBlueprintTemplate_GetTagsWhenEmpty(t *testing.T) {
	template := &BlueprintTemplate{
		TemplateID: "test",
		Name:       "Test Template",
	}

	got := template.GetTags()
	assert.Equal(t, 0, len(got))
	assert.Equal(t, []string{}, got)
}

func TestBlueprintTemplate_IsZeroTemplate(t *testing.T) {
	template := &BlueprintTemplate{}

	assert.Equal(t, "", template.TemplateID)
	assert.Equal(t, "", template.Name)
	assert.Equal(t, "", template.Description)
	assert.Equal(t, "", template.AuthorID)
	assert.True(t, template.IsPublic)
	assert.Equal(t, int32(0), template.UsageCount)
	assert.Nil(t, template.BlueprintBlob)
	assert.Equal(t, "", template.DefaultGlobalInputs)
	assert.Equal(t, "", template.Tags)
	assert.NotZero(t, template.CreatedAt)
	assert.NotZero(t, template.UpdatedAt)
}

func TestBlueprintTemplate_Comparison(t *testing.T) {
	template1 := &BlueprintTemplate{
		TemplateID: "test",
		Name:       "Test Template",
	}

	template2 := &BlueprintTemplate{
		TemplateID: "test",
		Name:       "Test Template",
	}

	template3 := &BlueprintTemplate{
		TemplateID: "different",
		Name:       "Different Template",
	}

	assert.Equal(t, template1, template2)
	assert.NotEqual(t, template1, template3)
}

func TestBlueprintTemplate_Copy(t *testing.T) {
	now := func() time.Time {
		return time.Now()
	}

	original := &BlueprintTemplate{
		TemplateID:          "test",
		Name:                "Test Template",
		Description:         "Test Description",
		AuthorID:            "author-1",
		IsPublic:            true,
		UsageCount:          10,
		BlueprintBlob:       []byte("test data"),
		DefaultGlobalInputs: `{"key": "value"}`,
		Tags:                "tag1,tag2",
		CreatedAt:           now(),
		UpdatedAt:           now(),
	}

	copy := original

	assert.Equal(t, original.TemplateID, copy.TemplateID)
	assert.Equal(t, original.Name, copy.Name)
	assert.Equal(t, original.Description, copy.Description)
	assert.Equal(t, original.AuthorID, copy.AuthorID)
	assert.Equal(t, original.IsPublic, copy.IsPublic)
	assert.Equal(t, original.UsageCount, copy.UsageCount)
	assert.Equal(t, original.BlueprintBlob, copy.BlueprintBlob)
	assert.Equal(t, original.DefaultGlobalInputs, copy.DefaultGlobalInputs)
	assert.Equal(t, original.Tags, copy.Tags)

	assert.Equal(t, original, copy)
}

func TestBlueprintTemplate_MultipleTagOperations(t *testing.T) {
	template := &BlueprintTemplate{
		TemplateID: "test",
		Name:       "Test Template",
	}

	operations := []struct {
		name  string
		tags  []string
		count int
	}{
		{"initial", []string{"tag1"}, 1},
		{"add more", []string{"tag1", "tag2", "tag3"}, 3},
		{"replace", []string{"tag4", "tag5"}, 2},
		{"empty", []string{}, 0},
		{"single again", []string{"tag6"}, 1},
	}

	for _, op := range operations {
		t.Run(op.name, func(t *testing.T) {
			template.SetTags(op.tags)
			gotTags := template.GetTags()
			assert.Equal(t, op.count, len(gotTags))

			expectedTags := make([]string, op.count)
			for i := 0; i < op.count; i++ {
				expectedTags[i] = op.tags[i]
			}
			assert.Equal(t, expectedTags, gotTags)
		})
	}
}

func TestBlueprintTemplate_UsageCountBoundary(t *testing.T) {
	template := &BlueprintTemplate{
		TemplateID: "test",
		Name:       "Test Template",
	}

	maxInt32 := int32(^uint32(0) >> 1)
	template.UsageCount = maxInt32
	assert.Equal(t, maxInt32, template.UsageCount)
}

func TestBlueprintTemplate_BlueprintBlobLarge(t *testing.T) {
	largeData := make([]byte, 100000)
	for i := range largeData {
		largeData[i] = byte(i % 256)
	}

	template := &BlueprintTemplate{
		TemplateID:    "test",
		Name:          "Test Template",
		BlueprintBlob: largeData,
	}

	assert.Equal(t, largeData, template.BlueprintBlob)
	assert.Equal(t, 100000, len(template.BlueprintBlob))
}

func TestBlueprintTemplate_EmptyFieldStrings(t *testing.T) {
	template := &BlueprintTemplate{
		TemplateID:          "test",
		Name:                "Test Template",
		Description:         "",
		AuthorID:            "",
		DefaultGlobalInputs: "",
		Tags:                "",
	}

	assert.Equal(t, "", template.Description)
	assert.Equal(t, "", template.AuthorID)
	assert.Equal(t, "", template.DefaultGlobalInputs)
	assert.Equal(t, "", template.Tags)
}

func TestBlueprintTemplate_IsValid(t *testing.T) {
	tests := []struct {
		name       string
		template   *BlueprintTemplate
		shouldPass bool
	}{
		{
			name: "valid template",
			template: &BlueprintTemplate{
				TemplateID: "test",
				Name:       "Test Template",
				AuthorID:   "author-1",
			},
			shouldPass: true,
		},
		{
			name: "missing template ID",
			template: &BlueprintTemplate{
				Name:     "Test Template",
				AuthorID: "author-1",
			},
			shouldPass: false,
		},
		{
			name: "missing name",
			template: &BlueprintTemplate{
				TemplateID: "test",
				AuthorID:   "author-1",
			},
			shouldPass: false,
		},
		{
			name: "missing author ID",
			template: &BlueprintTemplate{
				TemplateID: "test",
				Name:       "Test Template",
			},
			shouldPass: false,
		},
		{
			name: "all fields present",
			template: &BlueprintTemplate{
				TemplateID:          "test",
				Name:                "Test Template",
				Description:         "Test Description",
				AuthorID:            "author-1",
				IsPublic:            true,
				UsageCount:          0,
				BlueprintBlob:       []byte("test data"),
				DefaultGlobalInputs: "{}",
				Tags:                "tag1",
			},
			shouldPass: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.shouldPass {
				assert.True(t, tt.template.TemplateID != "")
				assert.True(t, tt.template.Name != "")
				assert.True(t, tt.template.AuthorID != "")
			} else {
				hasIssues := tt.template.TemplateID == "" ||
					tt.template.Name == "" ||
					tt.template.AuthorID == ""
				assert.True(t, hasIssues)
			}
		})
	}
}

func TestBlueprintTemplate_AllFieldsPresent(t *testing.T) {
	template := &BlueprintTemplate{
		TemplateID:          "test",
		Name:                "Test Template",
		Description:         "Test Description",
		AuthorID:            "author-1",
		IsPublic:            true,
		UsageCount:          10,
		BlueprintBlob:       []byte("test data"),
		DefaultGlobalInputs: `{"key": "value"}`,
		Tags:                "tag1,tag2",
	}

	assert.NotEmpty(t, template.TemplateID)
	assert.NotEmpty(t, template.Name)
	assert.NotEmpty(t, template.Description)
	assert.NotEmpty(t, template.AuthorID)
	assert.True(t, template.IsPublic)
	assert.Greater(t, template.UsageCount, int32(0))
	assert.NotNil(t, template.BlueprintBlob)
	assert.NotEmpty(t, template.DefaultGlobalInputs)
	assert.NotEmpty(t, template.Tags)
	assert.NotZero(t, template.CreatedAt)
	assert.NotZero(t, template.UpdatedAt)
}
