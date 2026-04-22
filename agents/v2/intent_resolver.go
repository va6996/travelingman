package v2

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/va6996/travelingman/log"
	pb "github.com/va6996/travelingman/pb"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
	"github.com/va6996/travelingman/plugins/amadeus"
	"github.com/va6996/travelingman/plugins/nager"
)

// IntentResolver handles server-side resolution of locations and dates
type IntentResolver struct {
	locationTool *amadeus.LocationTool
	nagerClient  *nager.Client

	// Cache for resolved locations
	locationCache map[string]*pb.Location
	cacheMu       sync.RWMutex

	// Cache TTL
	cacheExpiry map[string]time.Time
}

// NewIntentResolver creates a new intent resolver
func NewIntentResolver(locationTool *amadeus.LocationTool, nagerClient *nager.Client) *IntentResolver {
	return &IntentResolver{
		locationTool:  locationTool,
		nagerClient:   nagerClient,
		locationCache: make(map[string]*pb.Location),
		cacheExpiry:   make(map[string]time.Time),
	}
}

// ResolveIntent resolves all locations and dates in an intent
func (r *IntentResolver) ResolveIntent(ctx context.Context, intent *pb_v2.Intent) error {
	if intent == nil {
		return fmt.Errorf("intent is nil")
	}

	// Determine country code from locale or default to US
	countryCode := "US"
	if intent.Locale != nil && intent.Locale.Country != "" {
		countryCode = intent.Locale.Country
	}

	// Resolve all segments in parallel
	var wg sync.WaitGroup
	errChan := make(chan error, len(intent.Segments))

	for name, segment := range intent.Segments {
		wg.Add(1)
		go func(segName string, seg *pb_v2.Segment) {
			defer wg.Done()

			switch seg.Type {
			case pb_v2.SegmentType_SEGMENT_TYPE_FLIGHT:
				if err := r.resolveFlightSegment(ctx, seg.GetFlight(), countryCode); err != nil {
					errChan <- fmt.Errorf("resolve flight %s: %w", segName, err)
				}
			case pb_v2.SegmentType_SEGMENT_TYPE_HOTEL:
				if err := r.resolveHotelSegment(ctx, seg.GetHotel(), countryCode); err != nil {
					errChan <- fmt.Errorf("resolve hotel %s: %w", segName, err)
				}
			}
		}(name, segment)
	}

	wg.Wait()
	close(errChan)

	// Collect errors (but don't fail on individual resolution failures)
	var errs []string
	for err := range errChan {
		errs = append(errs, err.Error())
	}

	if len(errs) > 0 {
		log.Warnf(ctx, "Intent resolution had %d issues: %v", len(errs), errs)
	}

	return nil
}

// resolveFlightSegment resolves locations and dates in a flight segment
func (r *IntentResolver) resolveFlightSegment(ctx context.Context, flight *pb_v2.FlightSegment, countryCode string) error {
	if flight == nil {
		return nil
	}

	// Resolve origin if needed
	if (flight.From == "" || flight.From == "HOME") && flight.FromQuery != "" {
		query := flight.FromQuery
		if strings.ToUpper(query) == "HOME" {
			// For HOME, use country to determine major airport
			query = r.getHomeCity(countryCode)
		}
		loc, err := r.resolveLocation(ctx, query)
		if err != nil {
			return fmt.Errorf("origin: %w", err)
		}
		flight.From = r.getBestIATACode(loc)
	}

	// Resolve destination if needed
	if (flight.To == "" || flight.To == "HOME") && flight.ToQuery != "" {
		query := flight.ToQuery
		if strings.ToUpper(query) == "HOME" {
			query = r.getHomeCity(countryCode)
		}
		loc, err := r.resolveLocation(ctx, query)
		if err != nil {
			return fmt.Errorf("destination: %w", err)
		}
		flight.To = r.getBestIATACode(loc)
	}

	// Resolve date if needed
	if flight.Date == "" && flight.DateQuery != "" {
		date, err := r.resolveDate(ctx, flight.DateQuery, countryCode)
		if err != nil {
			return fmt.Errorf("date: %w", err)
		}
		flight.Date = date
	}

	// Validate: if still no from/to, try using the query fields directly
	if flight.From == "" {
		return fmt.Errorf("could not resolve origin location")
	}
	if flight.To == "" {
		return fmt.Errorf("could not resolve destination location")
	}
	if flight.Date == "" {
		return fmt.Errorf("could not resolve departure date")
	}

	return nil
}

// resolveHotelSegment resolves location in a hotel segment
func (r *IntentResolver) resolveHotelSegment(ctx context.Context, hotel *pb_v2.HotelSegment, countryCode string) error {
	if hotel == nil {
		return nil
	}

	// Resolve location if needed
	if hotel.Location == "" && hotel.LocationQuery != "" {
		loc, err := r.resolveLocation(ctx, hotel.LocationQuery)
		if err != nil {
			return fmt.Errorf("location: %w", err)
		}
		// For hotels, use city code or first IATA code
		hotel.Location = r.getBestLocationCode(loc)
	}

	if hotel.Location == "" {
		return fmt.Errorf("could not resolve hotel location")
	}

	return nil
}

// resolveLocation resolves a location query to a Location object
func (r *IntentResolver) resolveLocation(ctx context.Context, query string) (*pb.Location, error) {
	query = strings.TrimSpace(query)

	// Check cache first
	cacheKey := strings.ToLower(query)
	r.cacheMu.RLock()
	if loc, ok := r.locationCache[cacheKey]; ok {
		if expiry, ok := r.cacheExpiry[cacheKey]; ok && time.Now().Before(expiry) {
			r.cacheMu.RUnlock()
			log.Debugf(ctx, "Location cache hit for: %s", query)
			return loc, nil
		}
	}
	r.cacheMu.RUnlock()

	// Call Amadeus location tool
	if r.locationTool != nil {
		locs, err := r.locationTool.Execute(ctx, &amadeus.LocationInput{Keyword: query})
		if err != nil {
			log.Warnf(ctx, "Location tool failed for '%s': %v, using fallback", query, err)
			loc := r.fallbackResolve(query)
			r.cacheMu.Lock()
			r.locationCache[cacheKey] = loc
			r.cacheExpiry[cacheKey] = time.Now().Add(24 * time.Hour)
			r.cacheMu.Unlock()
			return loc, nil
		}

		if len(locs) == 0 {
			log.Warnf(ctx, "No locations found for: %s, using fallback", query)
			loc := r.fallbackResolve(query)
			r.cacheMu.Lock()
			r.locationCache[cacheKey] = loc
			r.cacheExpiry[cacheKey] = time.Now().Add(24 * time.Hour)
			r.cacheMu.Unlock()
			return loc, nil
		}

		// Cache the first result
		result := locs[0]
		r.cacheMu.Lock()
		r.locationCache[cacheKey] = result
		r.cacheExpiry[cacheKey] = time.Now().Add(24 * time.Hour)
		r.cacheMu.Unlock()

		return result, nil
	}

	// No tool available, use fallback
	loc := r.fallbackResolve(query)
	r.cacheMu.Lock()
	r.locationCache[cacheKey] = loc
	r.cacheExpiry[cacheKey] = time.Now().Add(24 * time.Hour)
	r.cacheMu.Unlock()
	return loc, nil
}

// getHomeCity returns the home city for a given country code
func (r *IntentResolver) getHomeCity(countryCode string) string {
	switch countryCode {
	case "US":
		return "New York"
	case "GB", "UK":
		return "London"
	case "FR":
		return "Paris"
	case "DE":
		return "Berlin"
	case "JP":
		return "Tokyo"
	case "AU":
		return "Sydney"
	case "CA":
		return "Toronto"
	default:
		return "New York"
	}
}

// resolveDate resolves a date query to a concrete date
func (r *IntentResolver) resolveDate(ctx context.Context, query string, countryCode string) (string, error) {
	query = strings.ToLower(strings.TrimSpace(query))

	switch query {
	case "today":
		return time.Now().Format("2006-01-02"), nil

	case "tomorrow":
		return time.Now().AddDate(0, 0, 1).Format("2006-01-02"), nil

	case "next weekend":
		return r.calculateNextWeekend(), nil

	case "this weekend":
		return r.calculateThisWeekend(), nil

	case "next long weekend":
		if r.nagerClient != nil {
			return r.getNextLongWeekend(ctx, countryCode)
		}
		// Fallback to next weekend
		return r.calculateNextWeekend(), nil

	default:
		// Check if it's already a valid date
		if _, err := time.Parse("2006-01-02", query); err == nil {
			return query, nil
		}

		// Try to parse other formats
		return r.parseRelativeDate(query)
	}
}

// getBestIATACode extracts the best IATA code from a Location
func (r *IntentResolver) getBestIATACode(loc *pb.Location) string {
	if loc == nil {
		return ""
	}

	// Prefer specific airport codes over city codes
	if len(loc.IataCodes) > 0 {
		return loc.IataCodes[0]
	}

	// Fall back to city code
	if loc.CityCode != "" {
		return loc.CityCode
	}

	return ""
}

// getBestLocationCode gets the best code for hotel searches (city preferred)
func (r *IntentResolver) getBestLocationCode(loc *pb.Location) string {
	if loc == nil {
		return ""
	}

	// For hotels, city code is often better than airport
	if loc.CityCode != "" {
		return loc.CityCode
	}

	if len(loc.IataCodes) > 0 {
		return loc.IataCodes[0]
	}

	return loc.City
}

// fallbackResolve uses hardcoded mappings for common cities
func (r *IntentResolver) fallbackResolve(query string) *pb.Location {
	query = strings.ToUpper(strings.TrimSpace(query))

	mappings := map[string]*pb.Location{
		"NYC":           {City: "New York", CityCode: "NYC", IataCodes: []string{"JFK", "LGA", "EWR"}},
		"NEW YORK":      {City: "New York", CityCode: "NYC", IataCodes: []string{"JFK", "LGA", "EWR"}},
		"SFO":           {City: "San Francisco", CityCode: "SFO", IataCodes: []string{"SFO"}},
		"SAN FRANCISCO": {City: "San Francisco", CityCode: "SFO", IataCodes: []string{"SFO", "OAK", "SJC"}},
		"SF":            {City: "San Francisco", CityCode: "SFO", IataCodes: []string{"SFO"}},
		"LAX":           {City: "Los Angeles", CityCode: "LAX", IataCodes: []string{"LAX"}},
		"LOS ANGELES":   {City: "Los Angeles", CityCode: "LAX", IataCodes: []string{"LAX", "BUR", "LGB"}},
		"LA":            {City: "Los Angeles", CityCode: "LAX", IataCodes: []string{"LAX"}},
		"CHICAGO":       {City: "Chicago", CityCode: "CHI", IataCodes: []string{"ORD", "MDW"}},
		"CHI":           {City: "Chicago", CityCode: "CHI", IataCodes: []string{"ORD"}},
		"LONDON":        {City: "London", CityCode: "LON", IataCodes: []string{"LHR", "LGW", "STN"}},
		"PARIS":         {City: "Paris", CityCode: "PAR", IataCodes: []string{"CDG", "ORY"}},
		"PAR":           {City: "Paris", CityCode: "PAR", IataCodes: []string{"CDG"}},
		"TOKYO":         {City: "Tokyo", CityCode: "TYO", IataCodes: []string{"NRT", "HND"}},
		"TYO":           {City: "Tokyo", CityCode: "TYO", IataCodes: []string{"NRT"}},
		"ORLANDO":       {City: "Orlando", CityCode: "ORL", IataCodes: []string{"MCO", "SFB"}},
		"MCO":           {City: "Orlando", CityCode: "ORL", IataCodes: []string{"MCO"}},
		"MIAMI":         {City: "Miami", CityCode: "MIA", IataCodes: []string{"MIA", "FLL"}},
		"MIA":           {City: "Miami", CityCode: "MIA", IataCodes: []string{"MIA"}},
		"LAS VEGAS":     {City: "Las Vegas", CityCode: "LAS", IataCodes: []string{"LAS"}},
		"LAS":           {City: "Las Vegas", CityCode: "LAS", IataCodes: []string{"LAS"}},
		"SEATTLE":       {City: "Seattle", CityCode: "SEA", IataCodes: []string{"SEA"}},
		"SEA":           {City: "Seattle", CityCode: "SEA", IataCodes: []string{"SEA"}},
		"BOSTON":        {City: "Boston", CityCode: "BOS", IataCodes: []string{"BOS"}},
		"BOS":           {City: "Boston", CityCode: "BOS", IataCodes: []string{"BOS"}},
		"DENVER":        {City: "Denver", CityCode: "DEN", IataCodes: []string{"DEN"}},
		"DEN":           {City: "Denver", CityCode: "DEN", IataCodes: []string{"DEN"}},
		"ATLANTA":       {City: "Atlanta", CityCode: "ATL", IataCodes: []string{"ATL"}},
		"ATL":           {City: "Atlanta", CityCode: "ATL", IataCodes: []string{"ATL"}},
	}

	if loc, ok := mappings[query]; ok {
		return loc
	}

	// Return query as-is if no mapping
	return &pb.Location{
		City:      query,
		IataCodes: []string{query},
	}
}

// calculateNextWeekend returns the next weekend's Saturday
func (r *IntentResolver) calculateNextWeekend() string {
	now := time.Now()
	daysUntilSaturday := (6 - int(now.Weekday()) + 7) % 7
	if daysUntilSaturday == 0 {
		daysUntilSaturday = 7 // If today is Saturday, get next Saturday
	}
	return now.AddDate(0, 0, daysUntilSaturday).Format("2006-01-02")
}

// calculateThisWeekend returns this weekend's Saturday (or today if weekend)
func (r *IntentResolver) calculateThisWeekend() string {
	now := time.Now()
	weekday := int(now.Weekday())
	if weekday == 0 { // Sunday
		return now.Format("2006-01-02")
	}
	if weekday == 6 { // Saturday
		return now.Format("2006-01-02")
	}
	daysUntilSaturday := 6 - weekday
	return now.AddDate(0, 0, daysUntilSaturday).Format("2006-01-02")
}

// getNextLongWeekend fetches long weekends from Nager API
func (r *IntentResolver) getNextLongWeekend(ctx context.Context, countryCode string) (string, error) {
	year := time.Now().Year()
	weekends, err := r.nagerClient.GetLongWeekends(ctx, year, countryCode)
	if err != nil {
		return "", err
	}

	today := time.Now()
	for _, w := range weekends {
		start, err := time.Parse("2006-01-02", w.StartDate)
		if err != nil {
			continue
		}
		if start.After(today) || start.Equal(today) {
			return w.StartDate, nil
		}
	}

	// Try next year
	weekends, err = r.nagerClient.GetLongWeekends(ctx, year+1, countryCode)
	if err != nil {
		return "", err
	}

	if len(weekends) > 0 {
		return weekends[0].StartDate, nil
	}

	return "", fmt.Errorf("no long weekends found")
}

// parseRelativeDate attempts to parse various relative date formats
func (r *IntentResolver) parseRelativeDate(query string) (string, error) {
	// Handle "in X days/weeks/months"
	var num int
	var unit string

	if _, err := fmt.Sscanf(query, "in %d %s", &num, &unit); err == nil {
		now := time.Now()
		switch {
		case strings.Contains(unit, "day"):
			return now.AddDate(0, 0, num).Format("2006-01-02"), nil
		case strings.Contains(unit, "week"):
			return now.AddDate(0, 0, num*7).Format("2006-01-02"), nil
		case strings.Contains(unit, "month"):
			return now.AddDate(0, num, 0).Format("2006-01-02"), nil
		}
	}

	return "", fmt.Errorf("unable to parse date query: %s", query)
}

// ClearCache clears the location cache (useful for testing)
func (r *IntentResolver) ClearCache() {
	r.cacheMu.Lock()
	defer r.cacheMu.Unlock()

	r.locationCache = make(map[string]*pb.Location)
	r.cacheExpiry = make(map[string]time.Time)
}
