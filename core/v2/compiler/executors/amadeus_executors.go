package executors

import (
	"context"
	"fmt"
	"time"

	"github.com/va6996/travelingman/core/v2/compiler"
	pb "github.com/va6996/travelingman/pb"
	pb_v2 "github.com/va6996/travelingman/pb/v2"
	"github.com/va6996/travelingman/plugins/amadeus"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type AmadeusFlightExecutor struct {
	Client *amadeus.Client
}

func (e *AmadeusFlightExecutor) Execute(ctx context.Context, block *pb_v2.Block, inputs map[string]*pb_v2.VariableValue, st *compiler.SymbolTable) (map[string]*pb_v2.VariableValue, string, error) {
	// 1. Extract Inputs
	originVal, ok := inputs["origin"]
	if !ok || originVal.GetLocationVal() == nil {
		return nil, "", fmt.Errorf("missing or invalid input 'origin'")
	}
	destVal, ok := inputs["destination"]
	if !ok || destVal.GetLocationVal() == nil {
		return nil, "", fmt.Errorf("missing or invalid input 'destination'")
	}
	dateVal, ok := inputs["date"]
	if !ok {
		return nil, "", fmt.Errorf("missing input 'date'")
	}

	// Parse Date (String "YYYY-MM-DD" or Timestamp)
	var departureTime *timestamppb.Timestamp
	if dateVal.Type == pb_v2.VariableType_VAR_TYPE_DATE {
		t, err := time.Parse("2006-01-02", dateVal.GetStringVal())
		if err != nil {
			return nil, "", fmt.Errorf("invalid date format: %v", err)
		}
		departureTime = timestamppb.New(t)
	} else if dateVal.Type == pb_v2.VariableType_VAR_TYPE_DATETIME {
		departureTime = dateVal.GetDatetimeVal()
	} else {
		return nil, "", fmt.Errorf("date input must be DATE or DATETIME")
	}

	// 2. Build Request
	req := &pb.Transport{
		Type:                pb.TransportType_TRANSPORT_TYPE_FLIGHT,
		OriginLocation:      originVal.GetLocationVal(),
		DestinationLocation: destVal.GetLocationVal(),
		Details: &pb.Transport_Flight{
			Flight: &pb.Flight{
				DepartureTime: departureTime,
			},
		},
		TravelerCount: 1, // Default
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
	Client *amadeus.Client
}

func (e *AmadeusHotelExecutor) Execute(ctx context.Context, block *pb_v2.Block, inputs map[string]*pb_v2.VariableValue, st *compiler.SymbolTable) (map[string]*pb_v2.VariableValue, string, error) {
	// 1. Extract Inputs
	locVal, ok := inputs["location"]
	if !ok || locVal.GetLocationVal() == nil {
		return nil, "", fmt.Errorf("missing or invalid input 'location'")
	}
	checkInVal, ok := inputs["check_in"]
	if !ok {
		return nil, "", fmt.Errorf("missing input 'check_in'")
	}
	checkOutVal, ok := inputs["check_out"]
	if !ok {
		return nil, "", fmt.Errorf("missing input 'check_out'")
	}

	// Parse Dates
	var checkIn, checkOut *timestamppb.Timestamp

	// Helper to parse date
	parseDate := func(v *pb_v2.VariableValue) (*timestamppb.Timestamp, error) {
		if v.Type == pb_v2.VariableType_VAR_TYPE_DATE {
			t, err := time.Parse("2006-01-02", v.GetStringVal())
			if err != nil {
				return nil, err
			}
			return timestamppb.New(t), nil
		} else if v.Type == pb_v2.VariableType_VAR_TYPE_DATETIME {
			return v.GetDatetimeVal(), nil
		}
		return nil, fmt.Errorf("invalid date type")
	}

	var err error
	checkIn, err = parseDate(checkInVal)
	if err != nil {
		return nil, "", fmt.Errorf("invalid check_in: %w", err)
	}
	checkOut, err = parseDate(checkOutVal)
	if err != nil {
		return nil, "", fmt.Errorf("invalid check_out: %w", err)
	}

	// 2. Build Request (Accommodation Object)
	acc := &pb.Accommodation{
		Location:      locVal.GetLocationVal(),
		CheckIn:       checkIn,
		CheckOut:      checkOut,
		TravelerCount: 1, // Default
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
