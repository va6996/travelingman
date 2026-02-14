package v2

import (
	"fmt"

	"gorm.io/gorm"
)

// BlueprintTemplateRepository handles database operations for templates
type BlueprintTemplateRepository struct {
	db *gorm.DB
}

// NewBlueprintTemplateRepository creates a new repository
func NewBlueprintTemplateRepository(db *gorm.DB) *BlueprintTemplateRepository {
	return &BlueprintTemplateRepository{db: db}
}

// Create creates a new template
func (r *BlueprintTemplateRepository) Create(template *BlueprintTemplate) error {
	return r.db.Create(template).Error
}

// GetByID retrieves a template by its ID
func (r *BlueprintTemplateRepository) GetByID(templateID string) (*BlueprintTemplate, error) {
	var template BlueprintTemplate
	if err := r.db.First(&template, "template_id = ?", templateID).Error; err != nil {
		return nil, err
	}
	return &template, nil
}

// List retrieves templates with optional filters
func (r *BlueprintTemplateRepository) List(authorID, tag, searchQuery string, limit, offset int) ([]*BlueprintTemplate, int64, error) {
	var templates []*BlueprintTemplate
	var totalCount int64

	query := r.db.Model(&BlueprintTemplate{})

	// Filter by public only
	query = query.Where("is_public = ?", true)

	// Apply author filter
	if authorID != "" {
		query = query.Where("author_id = ?", authorID)
	}

	// Apply tag filter
	if tag != "" {
		query = query.Where("tags LIKE ?", fmt.Sprintf("%%%s%%", tag))
	}

	// Apply search query
	if searchQuery != "" {
		searchPattern := fmt.Sprintf("%%%s%%", searchQuery)
		query = query.Where(
			"name LIKE ? OR description LIKE ? OR tags LIKE ?",
			searchPattern, searchPattern, searchPattern,
		)
	}

	// Get total count
	if err := query.Count(&totalCount).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination and ordering
	query = query.Order("usage_count DESC, created_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}

	// Execute query
	if err := query.Find(&templates).Error; err != nil {
		return nil, 0, err
	}

	return templates, totalCount, nil
}

// IncrementUsageCount increments the usage counter for a template
func (r *BlueprintTemplateRepository) IncrementUsageCount(templateID string) error {
	return r.db.Model(&BlueprintTemplate{}).
		Where("template_id = ?", templateID).
		UpdateColumn("usage_count", gorm.Expr("usage_count + 1")).
		Error
}

// Update updates a template
func (r *BlueprintTemplateRepository) Update(template *BlueprintTemplate) error {
	return r.db.Save(template).Error
}

// Delete deletes a template
func (r *BlueprintTemplateRepository) Delete(templateID string) error {
	return r.db.Delete(&BlueprintTemplate{}, "template_id = ?", templateID).Error
}

// ListByAuthor retrieves all templates by a specific author
func (r *BlueprintTemplateRepository) ListByAuthor(authorID string, limit, offset int) ([]*BlueprintTemplate, int64, error) {
	return r.List(authorID, "", "", limit, offset)
}

// ListByTag retrieves templates with a specific tag
func (r *BlueprintTemplateRepository) ListByTag(tag string, limit, offset int) ([]*BlueprintTemplate, int64, error) {
	return r.List("", tag, "", limit, offset)
}

// Search performs a full-text search across templates
func (r *BlueprintTemplateRepository) Search(query string, limit, offset int) ([]*BlueprintTemplate, int64, error) {
	return r.List("", "", query, limit, offset)
}

// GetPopular retrieves the most popular templates
func (r *BlueprintTemplateRepository) GetPopular(limit int) ([]*BlueprintTemplate, error) {
	var templates []*BlueprintTemplate
	err := r.db.Where("is_public = ?", true).
		Order("usage_count DESC").
		Limit(limit).
		Find(&templates).Error
	return templates, err
}

// GetRecent retrieves the most recently created templates
func (r *BlueprintTemplateRepository) GetRecent(limit int) ([]*BlueprintTemplate, error) {
	var templates []*BlueprintTemplate
	err := r.db.Where("is_public = ?", true).
		Order("created_at DESC").
		Limit(limit).
		Find(&templates).Error
	return templates, err
}
