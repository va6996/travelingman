package v2

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	pb "github.com/va6996/travelingman/pb/v2"
)

// IntentParser validates and normalizes declarative intents
type IntentParser struct{}

// NewIntentParser creates a new intent parser
func NewIntentParser() *IntentParser {
	return &IntentParser{}
}

// Parse validates and normalizes an intent
func (p *IntentParser) Parse(intent *pb.Intent) error {
	if intent == nil {
		return fmt.Errorf("intent is nil")
	}

	// Validate version
	if intent.Version == "" {
		intent.Version = "2.0"
	}
	if intent.Version != "2.0" {
		return fmt.Errorf("unsupported intent version: %s", intent.Version)
	}

	// Validate name
	if intent.Name == "" {
		return fmt.Errorf("intent name is required")
	}

	// Set defaults for preferences
	if intent.Preferences == nil {
		intent.Preferences = &pb.Preferences{}
	}
	if intent.Preferences.Travelers == 0 {
		intent.Preferences.Travelers = 1
	}
	if intent.Preferences.Filters == nil {
		intent.Preferences.Filters = &pb.Filters{}
	}

	// Validate and normalize segments
	if len(intent.Segments) == 0 {
		return fmt.Errorf("at least one segment is required")
	}

	for name, segment := range intent.Segments {
		if err := p.validateSegment(name, segment, intent); err != nil {
			return fmt.Errorf("invalid segment '%s': %w", name, err)
		}
	}

	// Resolve references
	if err := p.resolveReferences(intent); err != nil {
		return fmt.Errorf("failed to resolve references: %w", err)
	}

	// Validate dates
	if err := p.validateDates(intent); err != nil {
		return fmt.Errorf("date validation failed: %w", err)
	}

	return nil
}

// validateSegment validates a single segment
func (p *IntentParser) validateSegment(name string, segment *pb.Segment, intent *pb.Intent) error {
	if segment == nil {
		return fmt.Errorf("segment is nil")
	}

	// Validate segment name
	if !isValidSegmentName(name) {
		return fmt.Errorf("invalid segment name '%s': must be lowercase letters, numbers, and underscores", name)
	}

	// Validate type
	switch segment.Type {
	case pb.SegmentType_SEGMENT_TYPE_FLIGHT:
		return p.validateFlightSegment(segment.GetFlight())
	case pb.SegmentType_SEGMENT_TYPE_HOTEL:
		return p.validateHotelSegment(segment.GetHotel())
	case pb.SegmentType_SEGMENT_TYPE_UNSPECIFIED:
		return fmt.Errorf("segment type is required")
	default:
		return fmt.Errorf("unsupported segment type: %v", segment.Type)
	}
}

// validateFlightSegment validates a flight segment
func (p *IntentParser) validateFlightSegment(flight *pb.FlightSegment) error {
	if flight == nil {
		return fmt.Errorf("flight segment is nil")
	}

	if flight.From == "" {
		return fmt.Errorf("flight 'from' is required")
	}

	if flight.To == "" {
		return fmt.Errorf("flight 'to' is required")
	}

	if flight.From == flight.To {
		return fmt.Errorf("flight origin and destination cannot be the same")
	}

	// Validate date or depart_after reference
	hasDate := flight.Date != ""
	hasDepartAfter := flight.DepartAfter != nil

	if !hasDate && !hasDepartAfter {
		return fmt.Errorf("flight requires either 'date' or 'depart_after' reference")
	}

	if hasDate {
		if err := validateDate(flight.Date); err != nil {
			return fmt.Errorf("invalid flight date: %w", err)
		}
	}

	return nil
}

// validateHotelSegment validates a hotel segment
func (p *IntentParser) validateHotelSegment(hotel *pb.HotelSegment) error {
	if hotel == nil {
		return fmt.Errorf("hotel segment is nil")
	}

	if hotel.Location == "" {
		return fmt.Errorf("hotel 'location' is required")
	}

	// Validate check-in
	hasCheckInDate := hotel.GetCheckInDate() != ""
	hasCheckInRef := hotel.GetCheckInRef() != nil

	if !hasCheckInDate && !hasCheckInRef {
		return fmt.Errorf("hotel requires either 'check_in_date' or 'check_in_ref'")
	}

	if hasCheckInDate {
		if err := validateDate(hotel.GetCheckInDate()); err != nil {
			return fmt.Errorf("invalid hotel check_in_date: %w", err)
		}
	}

	// Validate duration
	hasNights := hotel.Nights > 0
	hasCheckOutDate := hotel.GetCheckOutDate() != ""
	hasCheckOutRef := hotel.GetCheckOutRef() != nil

	if !hasNights && !hasCheckOutDate && !hasCheckOutRef {
		return fmt.Errorf("hotel requires duration: specify 'nights', 'check_out_date', or 'check_out_ref'")
	}

	if hasCheckOutDate {
		if err := validateDate(hotel.GetCheckOutDate()); err != nil {
			return fmt.Errorf("invalid hotel check_out_date: %w", err)
		}
	}

	return nil
}

// resolveReferences resolves and validates all references in the intent
func (p *IntentParser) resolveReferences(intent *pb.Intent) error {
	// Build set of valid segment names
	segmentNames := make(map[string]bool)
	for name := range intent.Segments {
		segmentNames[name] = true
	}

	// Check all references
	for segName, segment := range intent.Segments {
		switch segment.Type {
		case pb.SegmentType_SEGMENT_TYPE_FLIGHT:
			flight := segment.GetFlight()
			if flight != nil && flight.DepartAfter != nil {
				if err := p.validateReference(flight.DepartAfter, segmentNames, segName); err != nil {
					return fmt.Errorf("invalid depart_after in segment '%s': %w", segName, err)
				}
			}

		case pb.SegmentType_SEGMENT_TYPE_HOTEL:
			hotel := segment.GetHotel()
			if hotel != nil {
				if hotel.GetCheckInRef() != nil {
					if err := p.validateReference(hotel.GetCheckInRef(), segmentNames, segName); err != nil {
						return fmt.Errorf("invalid check_in_ref in segment '%s': %w", segName, err)
					}
				}
				if hotel.GetCheckOutRef() != nil {
					if err := p.validateReference(hotel.GetCheckOutRef(), segmentNames, segName); err != nil {
						return fmt.Errorf("invalid check_out_ref in segment '%s': %w", segName, err)
					}
				}
			}
		}
	}

	return nil
}

// validateReference validates a single reference
func (p *IntentParser) validateReference(ref *pb.SegmentReference, segmentNames map[string]bool, currentSegment string) error {
	if ref == nil {
		return fmt.Errorf("reference is nil")
	}

	if ref.Segment == "" {
		return fmt.Errorf("reference segment is required")
	}

	if !segmentNames[ref.Segment] {
		return fmt.Errorf("referenced segment '%s' does not exist", ref.Segment)
	}

	// Prevent self-reference
	if ref.Segment == currentSegment {
		return fmt.Errorf("segment cannot reference itself")
	}

	// Validate field name
	validFields := map[string]bool{
		"start_time": true,
		"end_time":   true,
		"cost":       true,
		"location":   true,
		"from":       true,
		"to":         true,
	}

	if ref.Field != "" && !validFields[ref.Field] {
		return fmt.Errorf("invalid reference field '%s', must be one of: start_time, end_time, cost, location, from, to", ref.Field)
	}

	return nil
}

// validateDates checks for date consistency
func (p *IntentParser) validateDates(intent *pb.Intent) error {
	now := time.Now()
	maxFutureDate := now.AddDate(0, 0, 330) // 330 days from now

	for segName, segment := range intent.Segments {
		switch segment.Type {
		case pb.SegmentType_SEGMENT_TYPE_FLIGHT:
			flight := segment.GetFlight()
			if flight != nil && flight.Date != "" {
				date, err := time.Parse("2006-01-02", flight.Date)
				if err != nil {
					return fmt.Errorf("segment '%s': invalid date format", segName)
				}

				if date.Before(now) {
					return fmt.Errorf("segment '%s': date is in the past", segName)
				}

				if date.After(maxFutureDate) {
					return fmt.Errorf("segment '%s': date is too far in the future (max 330 days)", segName)
				}
			}

		case pb.SegmentType_SEGMENT_TYPE_HOTEL:
			hotel := segment.GetHotel()
			if hotel != nil && hotel.GetCheckInDate() != "" {
				date, err := time.Parse("2006-01-02", hotel.GetCheckInDate())
				if err != nil {
					return fmt.Errorf("segment '%s': invalid check_in_date format", segName)
				}

				if date.Before(now) {
					return fmt.Errorf("segment '%s': check_in_date is in the past", segName)
				}

				if date.After(maxFutureDate) {
					return fmt.Errorf("segment '%s': check_in_date is too far in the future", segName)
				}
			}
		}
	}

	return nil
}

// isValidSegmentName checks if a segment name is valid
func isValidSegmentName(name string) bool {
	if name == "" {
		return false
	}
	// Must match: lowercase letters, numbers, underscores
	match, _ := regexp.MatchString("^[a-z][a-z0-9_]*$", name)
	return match
}

// validateDate validates a date string
func validateDate(date string) error {
	if date == "" {
		return fmt.Errorf("date is empty")
	}

	_, err := time.Parse("2006-01-02", date)
	if err != nil {
		return fmt.Errorf("date must be in YYYY-MM-DD format")
	}

	return nil
}

// NormalizeLocation normalizes location strings
func NormalizeLocation(loc string) string {
	// Convert to uppercase
	loc = strings.ToUpper(strings.TrimSpace(loc))

	// Common city name mappings
	mappings := map[string]string{
		"NYC":           "NYC",
		"NEW YORK":      "NYC",
		"NEW YORK CITY": "NYC",
		"SAN FRANCISCO": "SFO",
		"SF":            "SFO",
		"LOS ANGELES":   "LAX",
		"LA":            "LAX",
		"CHICAGO":       "CHI",
		"LONDON":        "LON",
		"PARIS":         "PAR",
		"TOKYO":         "TYO",
		"NAPA":          "APC",
		"NAPA VALLEY":   "APC",
	}

	if mapped, ok := mappings[loc]; ok {
		return mapped
	}

	return loc
}
