package v2

import (
	"time"
)

// BlueprintTemplate represents a reusable blueprint template
type BlueprintTemplate struct {
	TemplateID          string    `gorm:"primaryKey;size:16"`
	Name                string    `gorm:"not null;size:255"`
	Description         string    `gorm:"type:text"`
	AuthorID            string    `gorm:"size:255;index"`
	IsPublic            bool      `gorm:"default:true;index"`
	UsageCount          int32     `gorm:"default:0"`
	BlueprintBlob       []byte    `gorm:"type:blob;not null"`
	DefaultGlobalInputs string    `gorm:"type:text"` // JSON string
	Tags                string    `gorm:"size:500"`  // Comma-separated
	CreatedAt           time.Time `gorm:"autoCreateTime"`
	UpdatedAt           time.Time `gorm:"autoUpdateTime"`
}

// TableName overrides the table name
func (BlueprintTemplate) TableName() string {
	return "blueprint_templates"
}

// GetTags returns tags as a slice
func (t *BlueprintTemplate) GetTags() []string {
	if t.Tags == "" {
		return []string{}
	}
	return splitTags(t.Tags)
}

// SetTags sets tags from a slice
func (t *BlueprintTemplate) SetTags(tags []string) {
	t.Tags = JoinTags(tags)
}

// JoinTags joins a slice of tags into a comma-separated string (exported version)
func JoinTags(tags []string) string {
	return joinTags(tags)
}

// Helper functions for tag serialization
func splitTags(tags string) []string {
	if tags == "" {
		return []string{}
	}
	result := []string{}
	for _, tag := range splitString(tags, ",") {
		if trimmed := trimSpace(tag); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func joinTags(tags []string) string {
	if len(tags) == 0 {
		return ""
	}
	result := ""
	for i, tag := range tags {
		if i > 0 {
			result += ","
		}
		result += tag
	}
	return result
}

func splitString(s, sep string) []string {
	var result []string
	start := 0
	for i := 0; i < len(s); i++ {
		if i < len(s)-len(sep)+1 && s[i:i+len(sep)] == sep {
			result = append(result, s[start:i])
			start = i + len(sep)
			i += len(sep) - 1
		}
	}
	result = append(result, s[start:])
	return result
}

func trimSpace(s string) string {
	start := 0
	end := len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\n' || s[start] == '\r') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\n' || s[end-1] == '\r') {
		end--
	}
	return s[start:end]
}
