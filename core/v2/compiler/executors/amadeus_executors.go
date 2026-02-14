package executors

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/va6996/travelingman/core/v2/compiler"
	pb "github.com/va6996/travelingman/pb"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
	"github.com/va6996/travelingman/plugins/amadeus"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// toLocation converts a VariableValue to a Location.
// It handles both Location objects and string IATA codes.
func toLocation(v *pb_v2.VariableValue) (*pb.Location, error) {
	if v == nil {
		return nil, fmt.Errorf("nil value")
	}

	// If it's already a Location, return it
	if v.GetLocationVal() != nil {
		return v.GetLocationVal(), nil
	}

	// If it's a string, treat it as an IATA code
	if v.Type == pb_v2.VariableType_VAR_TYPE_STRING {
		code := strings.TrimSpace(v.GetStringVal())
		if code == "" {
			return nil, fmt.Errorf("empty IATA code")
		}
		return &pb.Location{
			IataCodes: []string{code},
		}, nil
	}

	return nil, fmt.Errorf("cannot convert type %v to Location", v.Type)
}

// toDate converts a VariableValue to a timestamp.
// It handles DATE, DATETIME, STRING, and LIST types.
func toDate(v *pb_v2.VariableValue) (*timestamppb.Timestamp, error) {
	if v == nil {
		return nil, fmt.Errorf("nil value")
	}

	switch v.Type {
	case pb_v2.VariableType_VAR_TYPE_DATE:
		t, err := time.Parse("2006-01-02", v.GetDateVal())
		if err != nil {
			return nil, fmt.Errorf("invalid date format: %v", err)
		}
		return timestamppb.New(t), nil
	case pb_v2.VariableType_VAR_TYPE_DATETIME:
		return v.GetDatetimeVal(), nil
	case pb_v2.VariableType_VAR_TYPE_STRING:
		// Try to parse string as date in various formats
		dateStr := v.GetStringVal()
		t, err := time.Parse("2006-01-02", dateStr)
		if err == nil {
			return timestamppb.New(t), nil
		}
		// Try RFC3339 format
		t, err = time.Parse(time.RFC3339, dateStr)
		if err == nil {
			return timestamppb.New(t), nil
		}
		// Try just date portion of RFC3339
		t, err = time.Parse("2006-01-02T15:04:05Z", dateStr)
		if err == nil {
			return timestamppb.New(t), nil
		}
		return nil, fmt.Errorf("invalid date string '%s': %v", dateStr, err)
	case pb_v2.VariableType_VAR_TYPE_INT:
		// Parse int as Unix timestamp (seconds since epoch)
		numVal := v.GetIntVal()
		t := time.Unix(numVal, 0)
		return timestamppb.New(t), nil
	case pb_v2.VariableType_VAR_TYPE_LIST:
		// List type - this is malformed from the LLM
		// Return nil to indicate the date should be skipped or handled differently
		return nil, nil
	default:
		return nil, fmt.Errorf("cannot convert type %v to date", v.Type)
	}
}

type AmadeusFlightExecutor struct {
	Client amadeus.AmadeusClient
}

func (e *AmadeusFlightExecutor) Execute(ctx context.Context, block *pb_v2.Block, inputs map[string]*pb_v2.VariableValue, st *compiler.SymbolTable) (map[string]*pb_v2.VariableValue, string, error) {
	// 1. Extract Required Inputs
	originVal, ok := inputs["origin"]
	if !ok {
		return nil, "", fmt.Errorf("missing input 'origin'")
	}
	origin, err := toLocation(originVal)
	if err != nil {
		return nil, "", fmt.Errorf("invalid 'origin': %w", err)
	}

	destVal, ok := inputs["destination"]
	if !ok {
		return nil, "", fmt.Errorf("missing input 'destination'")
	}
	destination, err := toLocation(destVal)
	if err != nil {
		return nil, "", fmt.Errorf("invalid 'destination': %w", err)
	}

	dateVal, ok := inputs["date"]
	if !ok {
		return nil, "", fmt.Errorf("missing input 'date'")
	}
	departureTime, err := toDate(dateVal)
	if err != nil {
		return nil, "", fmt.Errorf("invalid 'date': %w", err)
	}

	// Validate date is not too far in the future (Amadeus limit: ~330 days)
	maxFutureDate := time.Now().AddDate(0, 0, 330)
	if departureTime.AsTime().After(maxFutureDate) {
		return nil, "", fmt.Errorf("date %s is too far in the future (max: 330 days from today). Please use dates within the next 11 months", departureTime.AsTime().Format("2006-01-02"))
	}

	// 2. Extract Optional Inputs with Defaults
	travelerCount := int32(1) // Default to 1 adult
	if adultsVal, ok := inputs["adults"]; ok {
		travelerCount = int32(adultsVal.GetIntVal())
		if travelerCount <= 0 {
			travelerCount = 1
		}
	}

	currency := "USD" // Default currency
	if currencyVal, ok := inputs["currency"]; ok {
		currency = currencyVal.GetStringVal()
		if currency == "" {
			currency = "USD"
		}
	}

	// Travel class preferences
	travelClass := pb.Class_CLASS_UNSPECIFIED
	if classVal, ok := inputs["class"]; ok {
		classStr := strings.ToUpper(classVal.GetStringVal())
		switch classStr {
		case "ECONOMY":
			travelClass = pb.Class_CLASS_ECONOMY
		case "PREMIUM_ECONOMY":
			travelClass = pb.Class_CLASS_PREMIUM_ECONOMY
		case "BUSINESS":
			travelClass = pb.Class_CLASS_BUSINESS
		case "FIRST":
			travelClass = pb.Class_CLASS_FIRST
		}
	}

	// 3. Build Request
	req := &pb.Transport{
		Type:                pb.TransportType_TRANSPORT_TYPE_FLIGHT,
		OriginLocation:      origin,
		DestinationLocation: destination,
		Details: &pb.Transport_Flight{
			Flight: &pb.Flight{
				DepartureTime: departureTime,
			},
		},
		TravelerCount: travelerCount,
		Cost: &pb.Cost{
			Currency: currency,
		},
	}

	// Add flight preferences if class is specified
	if travelClass != pb.Class_CLASS_UNSPECIFIED {
		req.FlightPreferences = &pb.FlightPreferences{
			TravelClass: travelClass,
		}
	}

	// 3. Call Amadeus
	// Note: We need to handle Client not being set in tests
	if e.Client == nil {
		return nil, "", fmt.Errorf("amadeus client not initialized")
	}

	results, err := e.Client.SearchFlights(ctx, req)
	if err != nil {
		return nil, "", fmt.Errorf("amadeus search failed: %w", err)
	}

	// 4. Wrap Result
	transportList := &pb_v2.TransportList{
		Values: results,
	}

	output := &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_LIST,
		Value: &pb_v2.VariableValue_TransportListVal{TransportListVal: transportList},
	}

	return map[string]*pb_v2.VariableValue{
		"options": output,
	}, block.Next["next"], nil
}

type AmadeusHotelExecutor struct {
	Client amadeus.AmadeusClient
}

func (e *AmadeusHotelExecutor) Execute(ctx context.Context, block *pb_v2.Block, inputs map[string]*pb_v2.VariableValue, st *compiler.SymbolTable) (map[string]*pb_v2.VariableValue, string, error) {
	// 1. Extract Inputs
	locVal, ok := inputs["location"]
	if !ok {
		return nil, "", fmt.Errorf("missing input 'location'")
	}
	location, err := toLocation(locVal)
	if err != nil {
		return nil, "", fmt.Errorf("invalid 'location': %w", err)
	}

	checkInVal, ok := inputs["check_in"]
	if !ok {
		return nil, "", fmt.Errorf("missing input 'check_in'")
	}
	checkIn, err := toDate(checkInVal)
	if err != nil {
		return nil, "", fmt.Errorf("invalid 'check_in': %w", err)
	}

	// Validate check_in date is not too far in the future
	maxFutureDate := time.Now().AddDate(0, 0, 330)
	if checkIn.AsTime().After(maxFutureDate) {
		return nil, "", fmt.Errorf("check_in date %s is too far in the future (max: 330 days from today). Please use dates within the next 11 months", checkIn.AsTime().Format("2006-01-02"))
	}

	checkOutVal, ok := inputs["check_out"]
	if !ok {
		return nil, "", fmt.Errorf("missing input 'check_out'")
	}
	checkOut, err := toDate(checkOutVal)
	if err != nil {
		return nil, "", fmt.Errorf("invalid 'check_out': %w", err)
	}

	// 2. Extract Optional Inputs with Defaults
	travelerCount := int32(1) // Default to 1 adult
	if adultsVal, ok := inputs["adults"]; ok {
		travelerCount = int32(adultsVal.GetIntVal())
		if travelerCount <= 0 {
			travelerCount = 1
		}
	}

	// Rating filter (e.g., 4 for 4+ stars)
	var minRating int32
	if ratingVal, ok := inputs["min_rating"]; ok {
		minRating = int32(ratingVal.GetIntVal())
	}

	// Room type preference
	var roomType string
	if roomTypeVal, ok := inputs["room_type"]; ok {
		roomType = roomTypeVal.GetStringVal()
	}

	// Amenities (comma-separated list)
	var amenities []string
	if amenitiesVal, ok := inputs["amenities"]; ok {
		amenitiesStr := amenitiesVal.GetStringVal()
		if amenitiesStr != "" {
			amenities = strings.Split(amenitiesStr, ",")
			for i := range amenities {
				amenities[i] = strings.TrimSpace(amenities[i])
			}
		}
	}

	// 3. Build Request (Accommodation Object)
	acc := &pb.Accommodation{
		Location:      location,
		CheckIn:       checkIn,
		CheckOut:      checkOut,
		TravelerCount: travelerCount,
		Cost:          &pb.Cost{Currency: "USD"},
	}

	// Add preferences if any filters are set
	if minRating > 0 || roomType != "" || len(amenities) > 0 {
		acc.Preferences = &pb.AccommodationPreferences{}
		if minRating > 0 {
			acc.Preferences.Rating = minRating
		}
		if roomType != "" {
			acc.Preferences.RoomType = roomType
		}
		if len(amenities) > 0 {
			acc.Preferences.Amenities = amenities
		}
	}

	// 3. Call Amadeus (Step A: Search Hotels by City)
	if e.Client == nil {
		return nil, "", fmt.Errorf("amadeus client not initialized")
	}

	// This returns a list of basic hotel info (Accommodation objects)
	listResp, err := e.Client.SearchHotelsByCity(ctx, acc)
	if err != nil {
		return nil, "", fmt.Errorf("amadeus hotel search failed: %w", err)
	}

	if len(listResp.Data) == 0 {
		return nil, "", fmt.Errorf("no hotels found in city")
	}

	// Step B: Get Offers for top 5 hotels
	var hotelIds []string
	for i, h := range listResp.Data {
		if i >= 5 {
			break
		}
		hotelIds = append(hotelIds, h.HotelId)
	}

	offers, err := e.Client.SearchHotelOffers(ctx, hotelIds, acc)
	if err != nil {
		// Fallback: just return the basic list if offers fail?
		// Or fail? Amadeus plugin logs errors but returns what it can.
		// Let's assume strict success for now.
		return nil, "", fmt.Errorf("amadeus offers search failed: %w", err)
	}

	// 4. Wrap Result
	accList := &pb_v2.AccommodationList{
		Values: offers,
	}

	output := &pb_v2.VariableValue{
		Type:  pb_v2.VariableType_VAR_TYPE_LIST,
		Value: &pb_v2.VariableValue_AccommodationListVal{AccommodationListVal: accList},
	}

	return map[string]*pb_v2.VariableValue{
		"options": output,
	}, block.Next["next"], nil
}
