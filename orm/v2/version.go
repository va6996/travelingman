package v2

import (
	"time"

	"gorm.io/gorm"
)

// ItineraryVersion represents a snapshot of an itinerary at a specific point in time.
// This enables versioning, branching, and rollback capabilities.
type ItineraryVersion struct {
	VersionID       string    `gorm:"primaryKey"`
	ExecutionID     string    `gorm:"index:idx_execution_versions"` // Links to the session
	ParentVersionID *string   `gorm:"index"`                        // Pointer to parent (nil for initial version)
	ContextBlob     []byte    `gorm:"type:blob"`                    // Serialized ExecutionContext
	BlueprintBlob   []byte    `gorm:"type:blob"`                    // Serialized Blueprint
	Metadata        string    `gorm:"type:text"`                    // Human-readable description
	CreatedBy       uint      `gorm:"index"`                        // User who created this version
	CreatedAt       time.Time `gorm:"autoCreateTime;index:idx_execution_versions"`
}

// TableName overrides the table name
func (ItineraryVersion) TableName() string {
	return "itinerary_versions"
}

// ItineraryVersionRepository provides database operations for versions
type ItineraryVersionRepository struct {
	db *gorm.DB
}

// NewItineraryVersionRepository creates a new repository
func NewItineraryVersionRepository(db *gorm.DB) *ItineraryVersionRepository {
	return &ItineraryVersionRepository{db: db}
}

// Create saves a new version
func (r *ItineraryVersionRepository) Create(version *ItineraryVersion) error {
	return r.db.Create(version).Error
}

// GetByVersionID retrieves a version by its ID
func (r *ItineraryVersionRepository) GetByVersionID(versionID string) (*ItineraryVersion, error) {
	var version ItineraryVersion
	err := r.db.Where("version_id = ?", versionID).First(&version).Error
	if err != nil {
		return nil, err
	}
	return &version, nil
}

// GetHistory retrieves all versions for an execution, ordered by creation time
func (r *ItineraryVersionRepository) GetHistory(executionID string) ([]ItineraryVersion, error) {
	var versions []ItineraryVersion
	err := r.db.Where("execution_id = ?", executionID).
		Order("created_at ASC").
		Find(&versions).Error
	return versions, err
}

// GetLatestVersion retrieves the most recent version for an execution
func (r *ItineraryVersionRepository) GetLatestVersion(executionID string) (*ItineraryVersion, error) {
	var version ItineraryVersion
	err := r.db.Where("execution_id = ?", executionID).
		Order("created_at DESC").
		First(&version).Error
	if err != nil {
		return nil, err
	}
	return &version, nil
}

// GetBranch retrieves all versions in a branch starting from a specific version
func (r *ItineraryVersionRepository) GetBranch(versionID string) ([]ItineraryVersion, error) {
	// Get the starting version first
	startVersion, err := r.GetByVersionID(versionID)
	if err != nil {
		return nil, err
	}

	// Get all versions with this execution ID
	allVersions, err := r.GetHistory(startVersion.ExecutionID)
	if err != nil {
		return nil, err
	}

	// Build a map for quick lookup
	versionMap := make(map[string]*ItineraryVersion)
	for i := range allVersions {
		versionMap[allVersions[i].VersionID] = &allVersions[i]
	}

	// Collect the branch (all descendants)
	var branch []ItineraryVersion
	current := startVersion
	for current != nil {
		branch = append(branch, *current)
		// Find next version in this branch (child with same execution ID)
		var nextVersion *ItineraryVersion
		for i := range allVersions {
			if allVersions[i].ParentVersionID != nil &&
				*allVersions[i].ParentVersionID == current.VersionID {
				nextVersion = &allVersions[i]
				break
			}
		}
		current = nextVersion
	}

	return branch, nil
}

// DeleteVersion removes a specific version (use with caution)
func (r *ItineraryVersionRepository) DeleteVersion(versionID string) error {
	return r.db.Where("version_id = ?", versionID).Delete(&ItineraryVersion{}).Error
}

// GetChildren retrieves all versions that have the given version as parent
func (r *ItineraryVersionRepository) GetChildren(parentVersionID string) ([]ItineraryVersion, error) {
	var versions []ItineraryVersion
	err := r.db.Where("parent_version_id = ?", parentVersionID).Find(&versions).Error
	return versions, err
}
